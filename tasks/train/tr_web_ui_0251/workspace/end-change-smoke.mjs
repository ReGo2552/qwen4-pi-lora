import assert from 'node:assert/strict';
import { decode } from './end-change-inputs.mjs';
import { calculate } from './end-change-engine.mjs';

const examples = [
  {
    "a": "2",
    "b": "ABA",
    "want": "1:0 1:1 1:2"
  },
  {
    "a": "1",
    "b": "BxB",
    "want": "1:0 2:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'end-change: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('end-change: public example passed');
