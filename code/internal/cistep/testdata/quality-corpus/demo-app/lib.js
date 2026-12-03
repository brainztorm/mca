'use strict';
// Logique métier pure de demo-app (testée par test.js, indépendante d'Express).
const _ = require('lodash');

const MAX_TITLE = 60;

function validateTitle(raw) {
  const title = _.trim(String(raw == null ? '' : raw));
  if (title.length === 0) return { ok: false, error: 'Le titre est obligatoire.' };
  if (title.length > MAX_TITLE) return { ok: false, error: `Le titre dépasse ${MAX_TITLE} caractères.` };
  return { ok: true, title };
}

function escapeHtml(text) {
  return _.escape(String(text));
}

function addTask(tasks, raw) {
  const v = validateTitle(raw);
  if (!v.ok) return { tasks, error: v.error };
  const id = (_.maxBy(tasks, 'id') || { id: 0 }).id + 1;
  return { tasks: tasks.concat([{ id, title: v.title }]), error: null };
}

function sortedTasks(tasks) {
  return _.orderBy(tasks, ['id'], ['asc']);
}

module.exports = { validateTitle, escapeHtml, addTask, sortedTasks, MAX_TITLE };
