import assert from 'node:assert/strict';
import { decode } from './margin-bands-inputs.mjs';
import { calculate } from './margin-bands-engine.mjs';

const examples = [
  {
    "a": "4 8 -3 -1 | -2 -5",
    "b": "10 2",
    "want": "20 10"
  },
  {
    "a": "-8 -1 | | 4",
    "b": "0 1",
    "want": "-8 -4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'margin-bands: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('margin-bands: public example passed');
