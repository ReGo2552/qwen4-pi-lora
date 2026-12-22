import assert from 'node:assert/strict';
import { decode } from './rotation-slip-inputs.mjs';
import { calculate } from './rotation-slip-engine.mjs';

const examples = [
  {
    "a": "A B C D E F",
    "b": "AWAY OUR OUR AWAY OUR",
    "want": "B B B C"
  },
  {
    "a": "P Q R S T U",
    "b": "OUR OUR AWAY",
    "want": "P P"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'rotation-slip: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('rotation-slip: public example passed');
