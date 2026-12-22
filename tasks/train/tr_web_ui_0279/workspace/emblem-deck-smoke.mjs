import assert from 'node:assert/strict';
import { decode } from './emblem-deck-inputs.mjs';
import { calculate } from './emblem-deck-engine.mjs';

const examples = [
  {
    "a": "a a x/a y/z",
    "b": "0:1 2:2 0:2",
    "want": "a invalid invalid"
  },
  {
    "a": "a b/a b/c a",
    "b": "0:1 1:2",
    "want": "invalid a"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'emblem-deck: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('emblem-deck: public example passed');
