import assert from 'node:assert/strict';
import { decode } from './cfa-origin-inputs.mjs';
import { calculate } from './cfa-origin-engine.mjs';

const examples = [
  {
    "a": "RGGB",
    "b": "1 1 0,0 1,0 0,1 1,1",
    "want": "BGGR"
  },
  {
    "a": "ABCD",
    "b": "0 0 1,0 0,1 -1,0",
    "want": "BCB"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'cfa-origin: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('cfa-origin: public example passed');
