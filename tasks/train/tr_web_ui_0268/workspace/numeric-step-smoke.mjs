import assert from 'node:assert/strict';
import { decode } from './numeric-step-inputs.mjs';
import { calculate } from './numeric-step-engine.mjs';

const examples = [
  {
    "a": "2 13 4",
    "b": "-3 4 13 18",
    "want": "2 6 10 10"
  },
  {
    "a": "-5 5 2",
    "b": "-4 0 5",
    "want": "-3 1 5"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'numeric-step: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('numeric-step: public example passed');
