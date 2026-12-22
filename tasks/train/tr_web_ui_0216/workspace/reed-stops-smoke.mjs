import assert from 'node:assert/strict';
import { decode } from './reed-stops-inputs.mjs';
import { calculate } from './reed-stops-engine.mjs';

const examples = [
  {
    "a": "60 64",
    "b": "0:-2 1:-1 / 00 10 11",
    "want": "61,65;59,63;57,61"
  },
  {
    "a": "40",
    "b": "-3:0 / 0 1",
    "want": "37;40"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'reed-stops: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('reed-stops: public example passed');
