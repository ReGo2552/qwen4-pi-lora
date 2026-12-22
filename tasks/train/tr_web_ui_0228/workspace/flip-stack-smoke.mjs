import assert from 'node:assert/strict';
import { decode } from './flip-stack-inputs.mjs';
import { calculate } from './flip-stack-engine.mjs';

const examples = [
  {
    "a": "red blue red ash",
    "b": "3 2",
    "want": "red/ash/blue/red"
  },
  {
    "a": "a b c",
    "b": "5 2",
    "want": "a/c/b"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'flip-stack: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('flip-stack: public example passed');
