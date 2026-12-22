import assert from 'node:assert/strict';
import { decode } from './meter-bands-inputs.mjs';
import { calculate } from './meter-bands-engine.mjs';

const examples = [
  {
    "a": "0 3 6 10 2",
    "b": "-4 3 6 7 11",
    "want": "0:good 3:warn 6:warn 7:bad 10:bad"
  },
  {
    "a": "0 3 6 10 6",
    "b": "0 3 7",
    "want": "0:warn 3:good 7:warn"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'meter-bands: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('meter-bands: public example passed');
