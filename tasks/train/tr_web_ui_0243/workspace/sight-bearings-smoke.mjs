import assert from 'node:assert/strict';
import { decode } from './sight-bearings-inputs.mjs';
import { calculate } from './sight-bearings-engine.mjs';

const examples = [
  {
    "a": "1 0",
    "b": "0 20 90 180",
    "want": "N N20W W S"
  },
  {
    "a": "1 1",
    "b": "0 -90 -180 -270",
    "want": "N45E S45E S45W N45W"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'sight-bearings: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('sight-bearings: public example passed');
