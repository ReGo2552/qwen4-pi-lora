import assert from 'node:assert/strict';
import { decode } from './cut-time-inputs.mjs';
import { calculate } from './cut-time-engine.mjs';

const examples = [
  {
    "a": "4 4 8 4",
    "b": "dt - t",
    "want": "2.00 1.00"
  },
  {
    "a": "8 4 8 16",
    "b": "- d -",
    "want": "2.00 1.50 0.50"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'cut-time: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('cut-time: public example passed');
