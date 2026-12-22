import assert from 'node:assert/strict';
import { decode } from './midsection-flow-inputs.mjs';
import { calculate } from './midsection-flow-engine.mjs';

const examples = [
  {
    "a": "7:1:-1 2:2:3",
    "b": "0 10",
    "want": "27.0,-5.5=21.5"
  },
  {
    "a": "5:2:2",
    "b": "3 8",
    "want": "20.0=20.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'midsection-flow: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('midsection-flow: public example passed');
