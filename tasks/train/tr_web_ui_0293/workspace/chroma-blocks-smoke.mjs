import assert from 'node:assert/strict';
import { decode } from './chroma-blocks-inputs.mjs';
import { calculate } from './chroma-blocks-engine.mjs';

const examples = [
  {
    "a": "1,2,9/3,6,9/8,9,7",
    "b": "0 0",
    "want": "3,9/9,7"
  },
  {
    "a": "2,8,4/8,2,6",
    "b": "1 0",
    "want": "5"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'chroma-blocks: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('chroma-blocks: public example passed');
