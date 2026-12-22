import assert from 'node:assert/strict';
import { decode } from './aspect-gates-inputs.mjs';
import { calculate } from './aspect-gates-engine.mjs';

const examples = [
  {
    "a": "6 4",
    "b": "1/1:3/2:a 3/2:2/1:b",
    "want": "b"
  },
  {
    "a": "0 2",
    "b": "0/1:2/1:x",
    "want": "-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'aspect-gates: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('aspect-gates: public example passed');
