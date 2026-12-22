import assert from 'node:assert/strict';
import { decode } from './pickup-marks-inputs.mjs';
import { calculate } from './pickup-marks-engine.mjs';

const examples = [
  {
    "a": "2 4",
    "b": "-1 0 1 2 5 6",
    "want": "- 0:1 0:2 1:1 1:4 2:1"
  },
  {
    "a": "0 3",
    "b": "0 2 3 5",
    "want": "1:1 1:3 2:1 2:3"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pickup-marks: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pickup-marks: public example passed');
