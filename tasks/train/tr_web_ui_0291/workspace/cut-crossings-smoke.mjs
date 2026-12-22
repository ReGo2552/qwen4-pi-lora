import assert from 'node:assert/strict';
import { decode } from './cut-crossings-inputs.mjs';
import { calculate } from './cut-crossings-engine.mjs';

const examples = [
  {
    "a": "-1 1 1 -1 0 1 -1",
    "b": "2.5 rising",
    "want": "1"
  },
  {
    "a": "5 0 -3 2 -1",
    "b": "3 falling",
    "want": "4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'cut-crossings: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('cut-crossings: public example passed');
