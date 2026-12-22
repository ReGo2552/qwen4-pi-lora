import assert from 'node:assert/strict';
import { decode } from './bell-table-inputs.mjs';
import { calculate } from './bell-table-engine.mjs';

const examples = [
  {
    "a": "ABCD",
    "b": "x 14",
    "want": "BADC/BDAC"
  },
  {
    "a": "ABCDE",
    "b": "3 x",
    "want": "BACED/ABECD"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'bell-table: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('bell-table: public example passed');
