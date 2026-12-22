import assert from 'node:assert/strict';
import { decode } from './smooth-handles-inputs.mjs';
import { calculate } from './smooth-handles-engine.mjs';

const examples = [
  {
    "a": "0,0",
    "b": "C:1,2,3,4 S:4,1,6,4 L:-3,1 S:2,2,4,0",
    "want": "5,6 -3,1"
  },
  {
    "a": "4,3",
    "b": "S:1,0,2,2 S:3,2,5,3",
    "want": "4,3 3,4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'smooth-handles: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('smooth-handles: public example passed');
