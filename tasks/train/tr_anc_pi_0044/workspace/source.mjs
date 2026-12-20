import { readFileSync } from 'node:fs';
import { basename, dirname, resolve } from 'node:path';

export function inputLines(text) {
  const clean = text.startsWith('\uFEFF') ? text.slice(1) : text;
  return clean.split(/\r\n|\n|\r/);
}

export function readDocument(path) {
  return readFileSync(path, 'utf8');
}

export function publicName(path) {
  return basename(path);
}

// A manifest is a JSON array of file names. Relative names are relative to the
// manifest, never to the directory from which the user invoked the reviewer.
export function readManifest(manifestPath) {
  const fullPath = resolve(manifestPath);
  const base = dirname(fullPath);
  const raw = readDocument(fullPath);
  const entries = JSON.parse(raw);
  if (!Array.isArray(entries)) {
    throw new TypeError('manifest must be an array');
  }
  return entries.map((entry,index) => {
    if (typeof entry !== 'string' || entry.length === 0) {
      throw new TypeError('manifest entry ' + (index + 1) + ' must be a nonempty filename');
    }
    return resolve(base,entry);
  });
}

export function previewFiles(paths) {
  return paths.map((path,index) => ({
    number:index + 1,
    name:publicName(path),
  }));
}
