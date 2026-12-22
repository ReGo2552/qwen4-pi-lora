import assert from 'node:assert/strict';
import { decode } from './alpha-matte-inputs.mjs';
import { calculate } from './alpha-matte-engine.mjs';

const examples = [
  {
    "a": "50 100 0",
    "b": "xor 50 25 80",
    "want": "50 75 80"
  },
  {
    "a": "120 50",
    "b": "in 50 150",
    "want": "50 50"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'alpha-matte: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('alpha-matte: public example passed');
