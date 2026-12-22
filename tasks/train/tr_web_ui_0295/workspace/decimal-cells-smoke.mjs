import assert from 'node:assert/strict';
import { decode } from './decimal-cells-inputs.mjs';
import { calculate } from './decimal-cells-engine.mjs';

const examples = [
  {
    "a": "-2,50 4.0 12345",
    "b": "3",
    "want": "_-2,50/__4.0/12345"
  },
  {
    "a": "1 33 -4",
    "b": "2",
    "want": "_1/33/-4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'decimal-cells: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('decimal-cells: public example passed');
