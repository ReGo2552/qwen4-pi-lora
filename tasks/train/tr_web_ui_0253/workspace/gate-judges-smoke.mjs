import assert from 'node:assert/strict';
import { decode } from './gate-judges-inputs.mjs';
import { calculate } from './gate-judges-engine.mjs';

const examples = [
  {
    "a": "81.35 3",
    "b": "1:M 1:T 2:T",
    "want": "52:133.35"
  },
  {
    "a": "10 2",
    "b": "0:T 3:M 1:T 1:T",
    "want": "2:12.00"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'gate-judges: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('gate-judges: public example passed');
