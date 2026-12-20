// BUG: incomplete implementation (no persistence, broken add/move)
const STORAGE_KEY = "kanban_tasks_v1";
let tasks = [];

function render() {
  for (const col of ["todo", "doing", "done"]) {
    const container = document.querySelector(`[data-column="${col}"] .cards`);
    if (container) container.innerHTML = "";
  }
}

document.addEventListener("DOMContentLoaded", render);
