import assert from 'node:assert/strict';
import { decode } from './track-sprints-inputs.mjs';
import { calculate } from './track-sprints-engine.mjs';

const examples = [
  {
    "a": "A B C",
    "b": "s:A,B,C plus:B f:C,A,B",
    "want": "B=27/C=12/A=11"
  },
  {
    "a": "olga vera",
    "b": "s:ghost,vera,vera,olga minus:olga",
    "want": "vera=5/olga=-17"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'track-sprints: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('track-sprints: public example passed');
