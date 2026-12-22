import assert from 'node:assert/strict';
import { decode } from './quatro-tags-inputs.mjs';
import { calculate } from './quatro-tags-engine.mjs';

const examples = [
  {
    "a": "0101 0111 0100 0110",
    "b": "0 1 2 3",
    "want": "0=0 1=1"
  },
  {
    "a": "0000 1111 1001 0110",
    "b": "0 1 1 2",
    "want": "invalid"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'quatro-tags: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('quatro-tags: public example passed');
