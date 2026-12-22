import assert from 'node:assert/strict';
import { decode } from './line-sums-inputs.mjs';
import { calculate } from './line-sums-engine.mjs';

const examples = [
  {
    "a": "-1,2/4,3",
    "b": "6",
    "want": "A"
  },
  {
    "a": "-1",
    "b": "-1",
    "want": "R1,C1,D,A"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'line-sums: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('line-sums: public example passed');
