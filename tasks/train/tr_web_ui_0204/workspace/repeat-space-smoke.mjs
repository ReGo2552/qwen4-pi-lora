import assert from 'node:assert/strict';
import { decode } from './repeat-space-inputs.mjs';
import { calculate } from './repeat-space-engine.mjs';

const examples = [
  {
    "a": "11 3",
    "b": "space 2",
    "want": "0.0 4.0 8.0"
  },
  {
    "a": "10 4",
    "b": "round 6",
    "want": "0.0 3.3 6.7"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'repeat-space: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('repeat-space: public example passed');
