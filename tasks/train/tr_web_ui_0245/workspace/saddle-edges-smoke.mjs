import assert from 'node:assert/strict';
import { decode } from './saddle-edges-inputs.mjs';
import { calculate } from './saddle-edges-engine.mjs';

const examples = [
  {
    "a": "6 0 6 0",
    "b": "3",
    "want": "NE SW"
  },
  {
    "a": "3 0 3 0",
    "b": "3",
    "want": "WN ES"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'saddle-edges: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('saddle-edges: public example passed');
