import assert from 'node:assert/strict';
import { decode } from './dense-cells-inputs.mjs';
import { calculate } from './dense-cells-engine.mjs';

const examples = [
  {
    "a": "3 2 1",
    "b": "4 dense",
    "want": "0:0 1:0 0:3"
  },
  {
    "a": "3 2 1",
    "b": "4 sparse",
    "want": "0:0 1:0 1:2"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'dense-cells: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('dense-cells: public example passed');
