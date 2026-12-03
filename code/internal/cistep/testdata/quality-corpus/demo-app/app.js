'use strict';
const express = require('express');
const fs = require('fs');
const path = require('path');
const { addTask, escapeHtml, sortedTasks } = require('./lib');

function page(title, body) {
  return `<!doctype html><html lang="fr"><head><meta charset="utf-8"><title>${escapeHtml(title)}</title></head>` +
    `<body><nav><a href="/">Accueil</a> | <a href="/tasks">Tâches</a></nav>${body}</body></html>`;
}

function createApp() {
  const app = express();
  app.use(express.urlencoded({ extended: false }));
  // Fixtures reproductibles : l'état initial est toujours le même au démarrage.
  let tasks = JSON.parse(fs.readFileSync(path.join(__dirname, 'fixtures', 'tasks.json'), 'utf8'));

  app.get('/health', (req, res) => res.json({ status: 'ok' }));

  app.get('/', (req, res) => {
    res.send(page('Demo App', '<h1>Demo App</h1><p>Application de démonstration MCA.</p><a id="tasks-link" href="/tasks">Tâches</a>'));
  });

  function renderTasks(error) {
    const items = sortedTasks(tasks).map((t) => `<li data-id="${t.id}">${escapeHtml(t.title)}</li>`).join('');
    const err = error ? `<p role="alert" id="error">${escapeHtml(error)}</p>` : '';
    return page('Tâches', `<h1>Tâches</h1>${err}<ul id="task-list">${items}</ul>` +
      '<form method="post" action="/tasks"><label>Titre <input name="title" id="title"></label>' +
      '<button type="submit" id="add">Ajouter</button></form>');
  }

  app.get('/tasks', (req, res) => res.send(renderTasks()));

  app.post('/tasks', (req, res) => {
    const r = addTask(tasks, req.body.title);
    tasks = r.tasks;
    res.status(r.error ? 400 : 200).send(renderTasks(r.error));
  });

  return app;
}

module.exports = { createApp };
