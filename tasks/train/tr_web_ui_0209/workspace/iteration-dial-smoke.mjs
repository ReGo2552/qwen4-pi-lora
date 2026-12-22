import assert from 'node:assert/strict';
import { decode } from './iteration-dial-inputs.mjs';
import { calculate } from './iteration-dial-engine.mjs';

const examples = [
  {
    "a": "4 2",
    "b": "alternate-reverse 0 1 4 6 8 10",
    "want": "100 75 0 50 100 100"
  },
  {
    "a": "4 1.5",
    "b": "normal 4 5 6 9",
    "want": "0 25 50 50"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'iteration-dial: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('iteration-dial: public example passed');
