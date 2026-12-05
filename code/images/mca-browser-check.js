// Test réel, au build de l'image, des trois navigateurs officiels et du serveur MCP (décision 3.4 de MCA-411) :
//  - Chromium lancé par le playwright-core de Playwright Test (étape CI playwright-fixed) ;
//  - Chromium lancé par le playwright-core que résout @playwright/mcp (agent UI) : même version, même révision,
//    donc un seul Chromium dans l'image ;
//  - Firefox et WebKit lancés par Playwright Test ;
//  - le vrai serveur playwright-mcp, démarré comme le fait l'agent UI, qui navigue sur une page locale.
const fs = require('fs');
const http = require('http');
const path = require('path');
const { spawn } = require('child_process');

const TEST_DIR = '/opt/mca/test/node_modules/@playwright/test';
const MCP_DIR = '/opt/mca/mcp/node_modules/@playwright/mcp';
const PAGE = '<title>mca-ok</title><h1>ok</h1>';
const MCP_TIMEOUT_MS = 120000;

function loadCore(dir) {
  const pkg = require.resolve('playwright-core/package.json', { paths: [dir] });
  return { version: require(pkg).version, api: require(path.dirname(pkg)) };
}

async function launchAndNavigate(label, browserType, options) {
  const browser = await browserType.launch({ headless: true, ...options });
  try {
    const page = await browser.newPage();
    await page.goto('data:text/html,' + PAGE);
    const title = await page.title();
    if (title !== 'mca-ok') {
      throw new Error(label + ' : navigation inattendue, titre = ' + title);
    }
    console.log(label + ' : ' + browserType.name() + ' ' + browser.version() + ' lancé et navigation OK (' + browserType.executablePath() + ')');
  } finally {
    await browser.close();
  }
}

// Dialogue MCP minimal sur stdio (un message JSON par ligne), sans dépendance.
function mcpSession(args) {
  const child = spawn('playwright-mcp', args, { stdio: ['pipe', 'pipe', 'pipe'] });
  const pending = new Map();
  let nextId = 1;
  let buffer = '';
  let stderr = '';
  let closed = null;
  child.stderr.on('data', (d) => { stderr += d; });
  child.stdout.on('data', (d) => {
    buffer += d;
    for (let nl = buffer.indexOf('\n'); nl >= 0; nl = buffer.indexOf('\n')) {
      const line = buffer.slice(0, nl).trim();
      buffer = buffer.slice(nl + 1);
      if (!line) continue;
      let msg;
      try { msg = JSON.parse(line); } catch (e) { continue; }
      const waiter = pending.get(msg.id);
      if (waiter) {
        pending.delete(msg.id);
        if (msg.error) waiter.reject(new Error('erreur MCP : ' + JSON.stringify(msg.error)));
        else waiter.resolve(msg.result);
      }
    }
  });
  const fail = (reason) => {
    closed = new Error(reason + (stderr ? '\n' + stderr : ''));
    for (const waiter of pending.values()) waiter.reject(closed);
    pending.clear();
  };
  child.on('error', (e) => fail('playwright-mcp ne démarre pas : ' + e.message));
  child.on('exit', (code) => fail('playwright-mcp arrêté (code ' + code + ')'));
  const send = (msg) => child.stdin.write(JSON.stringify({ jsonrpc: '2.0', ...msg }) + '\n');
  return {
    notify: (method) => send({ method }),
    request: (method, params) => new Promise((resolve, reject) => {
      if (closed) {
        reject(closed);
        return;
      }
      const id = nextId++;
      const timer = setTimeout(() => {
        pending.delete(id);
        reject(new Error('playwright-mcp : pas de réponse à ' + method + ' en ' + MCP_TIMEOUT_MS + ' ms' + (stderr ? '\n' + stderr : '')));
      }, MCP_TIMEOUT_MS);
      pending.set(id, {
        resolve: (v) => { clearTimeout(timer); resolve(v); },
        reject: (e) => { clearTimeout(timer); reject(e); },
      });
      send({ id, method, params });
    }),
    close: () => { child.removeAllListeners('exit'); child.kill('SIGKILL'); },
  };
}

async function checkMCPServer() {
  const server = http.createServer((req, res) => {
    res.writeHead(200, { 'Content-Type': 'text/html' });
    res.end(PAGE);
  });
  await new Promise((resolve) => server.listen(0, '127.0.0.1', resolve));
  const origin = 'http://127.0.0.1:' + server.address().port;
  const outDir = fs.mkdtempSync('/tmp/mca-browser-check-');
  // Mêmes options que l'agent UI (BuildPlaywrightMCPConfig, code/internal/worker/ui.go).
  const session = mcpSession(['--headless', '--isolated', '--no-sandbox', '--browser', 'chromium', '--allowed-origins', origin, '--output-dir', outDir]);
  try {
    const init = await session.request('initialize', {
      protocolVersion: '2024-11-05', capabilities: {}, clientInfo: { name: 'mca-browser-check', version: '1' },
    });
    session.notify('notifications/initialized');
    const listed = await session.request('tools/list', {});
    const names = (listed.tools || []).map((t) => t.name);
    if (!names.includes('browser_navigate') || !names.includes('browser_snapshot')) {
      throw new Error('outils MCP attendus absents : ' + names.join(', '));
    }
    const result = await session.request('tools/call', { name: 'browser_navigate', arguments: { url: origin + '/' } });
    const text = (result.content || []).map((c) => c.text || '').join('\n');
    if (result.isError || !text.includes('mca-ok')) {
      throw new Error('navigation MCP inattendue : ' + text);
    }
    console.log('Serveur playwright-mcp (@playwright/mcp ' + require(MCP_DIR + '/package.json').version + ', serveur ' + ((init.serverInfo || {}).version || '?') + ') : ' + names.length + ' outils, Chromium lancé et navigation OK');
  } finally {
    session.close();
    server.close();
    fs.rmSync(outDir, { recursive: true, force: true });
  }
}

// L'image ne doit contenir qu'un Chromium : une seule révision par navigateur sous PLAYWRIGHT_BROWSERS_PATH.
function checkSingleRevisions() {
  const root = process.env.PLAYWRIGHT_BROWSERS_PATH || '/ms-playwright';
  const dirs = fs.readdirSync(root).filter((d) => /-\d+$/.test(d)).sort();
  const byBrowser = {};
  for (const d of dirs) {
    const name = d.replace(/-\d+$/, '');
    (byBrowser[name] = byBrowser[name] || []).push(d);
  }
  for (const name of ['chromium', 'firefox', 'webkit']) {
    const found = byBrowser[name] || [];
    if (found.length !== 1) {
      throw new Error(root + ' : ' + found.length + ' révision(s) de ' + name + ' au lieu d\'une seule (' + found.join(', ') + ')');
    }
  }
  const duplicated = Object.values(byBrowser).filter((found) => found.length > 1);
  if (duplicated.length > 0) {
    throw new Error(root + ' : révisions en double : ' + duplicated.map((found) => found.join(' + ')).join(' ; '));
  }
  console.log(root + ' : une seule révision par navigateur (' + dirs.join(', ') + ')');
}

(async () => {
  const test = loadCore(TEST_DIR);
  const mcp = loadCore(MCP_DIR);
  if (test.version !== mcp.version) {
    throw new Error('playwright-core non aligné : Playwright Test ' + test.version + ', @playwright/mcp ' + mcp.version);
  }
  console.log('playwright-core aligné : ' + test.version + ' pour Playwright Test et @playwright/mcp');
  if (test.api.chromium.executablePath() !== mcp.api.chromium.executablePath()) {
    throw new Error('Chromium en double : ' + test.api.chromium.executablePath() + ' et ' + mcp.api.chromium.executablePath());
  }
  await launchAndNavigate('Playwright Test (CI)', test.api.chromium, { args: ['--no-sandbox'] });
  await launchAndNavigate('@playwright/mcp (agent UI)', mcp.api.chromium, { args: ['--no-sandbox'] });
  await launchAndNavigate('Playwright Test (CI)', test.api.firefox, {});
  await launchAndNavigate('Playwright Test (CI)', test.api.webkit, {});
  await checkMCPServer();
  checkSingleRevisions();
})().catch((e) => {
  console.error('Échec du test navigateur :', e);
  process.exit(1);
});
