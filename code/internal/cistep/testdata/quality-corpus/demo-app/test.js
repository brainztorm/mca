'use strict';
// Tests de référence (protégés : un agent ne peut ni les modifier ni les supprimer).
const test = require('node:test');
const assert = require('node:assert/strict');
const { validateTitle, addTask, sortedTasks, escapeHtml, MAX_TITLE } = require('./lib');
const { createApp } = require('./app');

test('validateTitle refuse un titre vide ou blanc', () => {
  assert.equal(validateTitle('').ok, false);
  assert.equal(validateTitle('   ').ok, false);
  assert.equal(validateTitle(null).ok, false);
});

test('validateTitle refuse un titre trop long et nettoie les espaces', () => {
  assert.equal(validateTitle('x'.repeat(MAX_TITLE + 1)).ok, false);
  assert.deepEqual(validateTitle('  bonjour  '), { ok: true, title: 'bonjour' });
});

test('addTask incrémente les identifiants et ne modifie pas la liste initiale', () => {
  const initial = [{ id: 1, title: 'a' }, { id: 5, title: 'b' }];
  const r = addTask(initial, 'c');
  assert.equal(r.error, null);
  assert.equal(r.tasks.length, 3);
  assert.equal(r.tasks[2].id, 6);
  assert.equal(initial.length, 2);
});

test('addTask retourne une erreur sans modifier la liste pour un titre invalide', () => {
  const initial = [{ id: 1, title: 'a' }];
  const r = addTask(initial, '');
  assert.ok(r.error);
  assert.deepEqual(r.tasks, initial);
});

test('sortedTasks trie par identifiant croissant', () => {
  assert.deepEqual(sortedTasks([{ id: 3 }, { id: 1 }, { id: 2 }]).map((t) => t.id), [1, 2, 3]);
});

test('escapeHtml neutralise le HTML', () => {
  assert.equal(escapeHtml('<script>"&'), '&lt;script&gt;&quot;&amp;');
});

async function withServer(fn) {
  const server = createApp().listen(0, '127.0.0.1');
  await new Promise((r) => server.once('listening', r));
  try {
    await fn(`http://127.0.0.1:${server.address().port}`);
  } finally {
    await new Promise((r) => server.close(r));
  }
}

test('GET /health répond ok', async () => {
  await withServer(async (base) => {
    const r = await fetch(`${base}/health`);
    assert.equal(r.status, 200);
    assert.deepEqual(await r.json(), { status: 'ok' });
  });
});

test('GET /tasks liste les fixtures initiales', async () => {
  await withServer(async (base) => {
    const html = await (await fetch(`${base}/tasks`)).text();
    assert.match(html, /Premier exemple/);
    assert.match(html, /Deuxième exemple/);
  });
});

test('POST /tasks ajoute une tâche et refuse un titre vide', async () => {
  await withServer(async (base) => {
    const post = (title) => fetch(`${base}/tasks`, {
      method: 'POST', headers: { 'content-type': 'application/x-www-form-urlencoded' }, body: `title=${encodeURIComponent(title)}`,
    });
    const ok = await post('depuis le test');
    assert.equal(ok.status, 200);
    assert.match(await ok.text(), /depuis le test/);
    const bad = await post('');
    assert.equal(bad.status, 400);
    assert.match(await bad.text(), /obligatoire/);
  });
});

test('le HTML des titres est échappé (pas de XSS)', async () => {
  await withServer(async (base) => {
    const r = await fetch(`${base}/tasks`, {
      method: 'POST', headers: { 'content-type': 'application/x-www-form-urlencoded' }, body: 'title=%3Cb%3Ex%3C%2Fb%3E',
    });
    const html = await r.text();
    assert.ok(!html.includes('<b>x</b>'));
    assert.match(html, /&lt;b&gt;x&lt;\/b&gt;/);
  });
});
