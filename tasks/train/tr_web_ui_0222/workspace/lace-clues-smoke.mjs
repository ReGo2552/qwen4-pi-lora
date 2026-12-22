import assert from 'node:assert/strict';
import { decode } from './lace-clues-inputs.mjs';
import { calculate } from './lace-clues-engine.mjs';

const examples = [
  {
    "a": "12/0.",
    "b": "H:0:0 H:0:0 V:0:1 H:1:0",
    "want": "2 -1 1"
  },
  {
    "a": "2",
    "b": "H:1:0 V:0:1",
    "want": "0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'lace-clues: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('lace-clues: public example passed');
