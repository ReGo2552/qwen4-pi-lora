import assert from 'node:assert/strict';
import { decode } from './winding-strip-inputs.mjs';
import { calculate } from './winding-strip-engine.mjs';

const examples = [
  {
    "a": "1:1 2:1 5:-1 6:-1",
    "b": "nonzero 0 1 2 5 6",
    "want": "01110"
  },
  {
    "a": "1:1 2:1 5:-1 6:-1",
    "b": "evenodd 0 1 2 5 6",
    "want": "01010"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'winding-strip: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('winding-strip: public example passed');
