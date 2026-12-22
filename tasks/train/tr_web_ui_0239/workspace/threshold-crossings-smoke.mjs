import assert from 'node:assert/strict';
import { decode } from './threshold-crossings-inputs.mjs';
import { calculate } from './threshold-crossings-engine.mjs';

const examples = [
  {
    "a": "0.25 0.5 0.5 0.75",
    "b": "0 0.5 0.5 0.1",
    "want": "0.25,0.5/-/0.5,0.25"
  },
  {
    "a": "0 1",
    "b": "0 1 0",
    "want": "1/1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'threshold-crossings: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('threshold-crossings: public example passed');
