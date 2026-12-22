import assert from 'node:assert/strict';
import { decode } from './soprano-duct-inputs.mjs';
import { calculate } from './soprano-duct-engine.mjs';

const examples = [
  {
    "a": "60 64 62 55 54",
    "b": "3",
    "want": "60>62:6 55>54:1"
  },
  {
    "a": "8 3 7",
    "b": "1 1 8",
    "want": "8>8:0 3>7:4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'soprano-duct: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('soprano-duct: public example passed');
