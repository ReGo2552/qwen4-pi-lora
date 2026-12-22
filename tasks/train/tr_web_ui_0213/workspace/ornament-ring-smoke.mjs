import assert from 'node:assert/strict';
import { decode } from './ornament-ring-inputs.mjs';
import { calculate } from './ornament-ring-engine.mjs';

const examples = [
  {
    "a": "60 62",
    "b": "1:-2,1 1:-1 2:2",
    "want": "58 61 59 60 64 62"
  },
  {
    "a": "40 40",
    "b": "3:6 0:7 2:-3",
    "want": "40 37 40"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'ornament-ring: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('ornament-ring: public example passed');
