import assert from 'node:assert/strict';
import { decode } from './stage-loop-inputs.mjs';
import { calculate } from './stage-loop-engine.mjs';

const examples = [
  {
    "a": "2 3 3 2 2",
    "b": "2 3",
    "want": "R:4 R:6 R:6 F:6 F:6"
  },
  {
    "a": "-2 -1 -3 0",
    "b": "8 7",
    "want": "R:0 R:0 F:0 R:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'stage-loop: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('stage-loop: public example passed');
