// Test réel de lancement ET de navigation avec les DEUX playwright-core de l'image :
//  - celui de Playwright Test (étape CI playwright-fixed) ;
//  - celui utilisé par @playwright/mcp (agent UI).
const path = require('path');

const cores = [
  ['Playwright Test (CI)', '/opt/mca/test/node_modules/@playwright/test'],
  ['@playwright/mcp (agent UI)', '/opt/mca/mcp/node_modules/@playwright/mcp'],
];

(async () => {
  for (const [label, dir] of cores) {
    const corePkg = require.resolve('playwright-core/package.json', { paths: [dir] });
    const { chromium } = require(path.dirname(corePkg));
    const browser = await chromium.launch({ headless: true, args: ['--no-sandbox'] });
    const page = await browser.newPage();
    await page.goto('data:text/html,<title>mca-ok</title><h1>ok</h1>');
    const title = await page.title();
    await browser.close();
    if (title !== 'mca-ok') {
      throw new Error(label + ' : navigation inattendue, titre = ' + title);
    }
    console.log(label + ' : playwright-core ' + require(corePkg).version + ', navigateur lancé et navigation OK');
  }
})().catch((e) => {
  console.error('Échec du test navigateur :', e);
  process.exit(1);
});
