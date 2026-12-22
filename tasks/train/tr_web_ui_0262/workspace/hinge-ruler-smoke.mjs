import assert from 'node:assert/strict';
import { decode } from './hinge-ruler-inputs.mjs';
import { calculate } from './hinge-ruler-engine.mjs';

const examples = [
  {
    "a": "3 2 4",
    "b": "-1 0 2 3 4 5 8 9",
    "want": "outside L0 L2 hinge hinge R0 R3 outside"
  },
  {
    "a": "2 0 2",
    "b": "1 2 3",
    "want": "L1 R0 R1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'hinge-ruler: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('hinge-ruler: public example passed');
