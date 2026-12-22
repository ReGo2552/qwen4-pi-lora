import assert from 'node:assert/strict';
import { decode } from './stepping-hole-inputs.mjs';
import { calculate } from './stepping-hole-engine.mjs';

const examples = [
  {
    "a": "AA./AB./...",
    "b": "H:0:1",
    "want": "AA./AB./..."
  },
  {
    "a": "AA./A../...",
    "b": "H:1:0",
    "want": "AA./.A./..."
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'stepping-hole: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('stepping-hole: public example passed');
