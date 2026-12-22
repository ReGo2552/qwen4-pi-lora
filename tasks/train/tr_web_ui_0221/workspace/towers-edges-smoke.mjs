import assert from 'node:assert/strict';
import { decode } from './towers-edges-inputs.mjs';
import { calculate } from './towers-edges-engine.mjs';

const examples = [
  {
    "a": "321/211/111",
    "b": "S 0 1 2",
    "want": "3 2 1"
  },
  {
    "a": "224/132/311",
    "b": "W 0 1 2",
    "want": "2 2 1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'towers-edges: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('towers-edges: public example passed');
