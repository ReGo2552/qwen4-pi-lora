import assert from 'node:assert/strict';
import { decode } from './village-gap-inputs.mjs';
import { calculate } from './village-gap-engine.mjs';

const examples = [
  {
    "a": "a-b b-c",
    "b": "a a b c",
    "want": "YNNY"
  },
  {
    "a": "a-b b-c",
    "b": "a b",
    "want": "YN"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'village-gap: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('village-gap: public example passed');
