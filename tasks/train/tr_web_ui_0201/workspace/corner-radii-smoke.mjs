import assert from 'node:assert/strict';
import { decode } from './corner-radii-inputs.mjs';
import { calculate } from './corner-radii-engine.mjs';

const examples = [
  {
    "a": "80 20",
    "b": "20 30 10 5",
    "want": "10.0 15.0 5.0 2.5"
  },
  {
    "a": "40 40",
    "b": "-6 0 0 0",
    "want": "0.0 0.0 0.0 0.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'corner-radii: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('corner-radii: public example passed');
