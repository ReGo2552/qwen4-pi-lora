import assert from 'node:assert/strict';
import { decode } from './handed-fan-inputs.mjs';
import { calculate } from './handed-fan-engine.mjs';

const examples = [
  {
    "a": "-2 2 0 -3 1",
    "b": "2:0 3:2",
    "want": "L2 R2 rest L3 miss"
  },
  {
    "a": "1 -1 2 4",
    "b": "0:1 0:3",
    "want": "R1 miss miss miss"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'handed-fan: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('handed-fan: public example passed');
