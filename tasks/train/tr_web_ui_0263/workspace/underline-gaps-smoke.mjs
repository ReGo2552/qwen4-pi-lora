import assert from 'node:assert/strict';
import { decode } from './underline-gaps-inputs.mjs';
import { calculate } from './underline-gaps-engine.mjs';

const examples = [
  {
    "a": "15 1",
    "b": "2:8 4:5 10:11",
    "want": "0:1 12:15"
  },
  {
    "a": "10 0",
    "b": "0:3 3:10",
    "want": "-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'underline-gaps: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('underline-gaps: public example passed');
