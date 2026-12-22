import assert from 'node:assert/strict';
import { decode } from './word-walk-inputs.mjs';
import { calculate } from './word-walk-engine.mjs';

const examples = [
  {
    "a": "ab/cd",
    "b": "ad aba ABCD",
    "want": "Y N Y"
  },
  {
    "a": "Aa/bc",
    "b": "aa aaa ba",
    "want": "Y N Y"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'word-walk: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('word-walk: public example passed');
