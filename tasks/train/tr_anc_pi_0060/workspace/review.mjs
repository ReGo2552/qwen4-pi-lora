import { inspect } from './make-order-only.mjs';
import { readDocument, publicName, readManifest, previewFiles } from './source.mjs';

function options(argv) {
  const files = [];
  let mode = 'json', positional = false;
  for (const word of argv) {
    if (!positional && word === '--') {
      positional = true;
      continue;
    }
    if (!positional && word.startsWith('--manifest=')) {
      const file = word.slice('--manifest='.length);
      if (!file) throw new Error('manifest filename is empty');
      files.push(...readManifest(file));
      continue;
    }
    if (!positional && word === '--preview') {
      mode = 'preview';
      continue;
    }
    if (!positional && word === '--lines') {
      mode = 'lines';
      continue;
    }
    if (!positional && word === '--help') {
      mode = 'help';
      continue;
    }
    if (!positional && word.startsWith('--')) throw new Error('unknown option: '+word);
    files.push(word);
  }
  return {mode, files};
}

function review({files, mode}) {
  if (mode === 'help') {
    console.log('review [--lines|--preview] [--manifest=PATH] [--] FILE...  (no files: one document on stdin)');
    return;
  }
  if (mode === 'preview') {
    // Preview intentionally lists even missing documents without opening them.
    console.log(JSON.stringify(previewFiles(files)));
    return;
  }
  if (!files.length) {
    console.log(JSON.stringify(inspect(readDocument(0))));
    return;
  }
  const entries = files.map(file => {
    const text = readDocument(file);
    return {source:publicName(file), result:inspect(text)};
  });
  if (mode === 'lines') {
    for (const row of entries) console.log(JSON.stringify(row));
  } else console.log(JSON.stringify(entries));
}

try {
  review(options(process.argv.slice(2)));
} catch (error) {
  console.error(error.message);
  process.exitCode = 2;
}
