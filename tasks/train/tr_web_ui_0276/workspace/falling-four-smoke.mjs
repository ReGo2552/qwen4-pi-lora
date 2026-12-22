import assert from 'node:assert/strict';
import { decode } from './falling-four-inputs.mjs';
import { calculate } from './falling-four-engine.mjs';

const examples = [
  {
    "a": "4 4",
    "b": "0 1 0 1 0 1 0 2",
    "want": "X:7"
  },
  {
    "a": "2 1",
    "b": "0 0 1",
    "want": "-:2"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'falling-four: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('falling-four: public example passed');
