export const $ = (selector) => document.querySelector(selector);
export const all = (selector) => [...document.querySelectorAll(selector)];
export function el(tag, attrs = {}, text = null) {
  const node = document.createElement(tag);
  for (const [k, v] of Object.entries(attrs))
    if (v !== null && v !== undefined) node.setAttribute(k, String(v));
  if (text !== null) node.textContent = text;
  return node;
}
export function put(selector, nodes) {
  $(selector).replaceChildren(...nodes);
}
const key = 'desk:' + location.pathname;
export function load(fallback) {
  try {
    const raw = localStorage.getItem(key);
    return raw === null ? structuredClone(fallback) : JSON.parse(raw);
  } catch {
    return structuredClone(fallback);
  }
}
export function save(value) {
  localStorage.setItem(key, JSON.stringify(value));
}
