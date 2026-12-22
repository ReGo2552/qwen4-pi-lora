import assert from 'node:assert/strict';
import { decode } from './band-legend-inputs.mjs';
import { calculate } from './band-legend-engine.mjs';

const examples = [
  {
    "a": "5:8:B 0:3:A",
    "b": "0 2 3 4 5 8 9",
    "want": "A@0 -@2 B@4 -@6"
  },
  {
    "a": "-3:0:sea 0:2:hill",
    "b": "-4 -3 0 1 2 3",
    "want": "-@0 sea@1 hill@2 -@5"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'band-legend: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('band-legend: public example passed');
