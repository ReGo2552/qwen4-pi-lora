import assert from 'node:assert/strict';
import { decode } from './ligature-caret-inputs.mjs';
import { calculate } from './ligature-caret-engine.mjs';

const examples = [
  {
    "a": "12 2 5 5 0 12 18",
    "b": "2 RTL",
    "want": "0 14 20 24"
  },
  {
    "a": "12 5 2",
    "b": "1 LTR",
    "want": "0 2 5 12"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'ligature-caret: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('ligature-caret: public example passed');
