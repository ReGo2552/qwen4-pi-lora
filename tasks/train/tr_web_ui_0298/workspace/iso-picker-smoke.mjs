import assert from 'node:assert/strict';
import { decode } from './iso-picker-inputs.mjs';
import { calculate } from './iso-picker-engine.mjs';

const examples = [
  {
    "a": "10 5 40 20",
    "b": "10,5 9,5 30,15",
    "want": "0,0 -1,0 1,0"
  },
  {
    "a": "0 0 16 8",
    "b": "0,-1 -8,4",
    "want": "-1,-1 0,1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'iso-picker: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('iso-picker: public example passed');
