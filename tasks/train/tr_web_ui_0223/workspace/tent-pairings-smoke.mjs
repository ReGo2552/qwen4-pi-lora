import assert from 'node:assert/strict';
import { decode } from './tent-pairings-inputs.mjs';
import { calculate } from './tent-pairings-engine.mjs';

const examples = [
  {
    "a": "T.T/...",
    "b": "0,1 1,0 1,0",
    "want": "0:0:1"
  },
  {
    "a": "T../.../..T",
    "b": "1,1",
    "want": "1:2:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'tent-pairings: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('tent-pairings: public example passed');
