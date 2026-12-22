import assert from 'node:assert/strict';
import { decode } from './wind-stems-inputs.mjs';
import { calculate } from './wind-stems-engine.mjs';

const examples = [
  {
    "a": "0 2.5 47.5 65 x",
    "b": "F L s O",
    "want": "O/s/F/FLs/?"
  },
  {
    "a": "-1 12 7.5",
    "b": "T I . o",
    "want": "?/I/I"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'wind-stems: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('wind-stems: public example passed');
