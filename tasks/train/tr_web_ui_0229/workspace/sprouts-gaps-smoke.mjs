import assert from 'node:assert/strict';
import { decode } from './sprouts-gaps-inputs.mjs';
import { calculate } from './sprouts-gaps-engine.mjs';

const examples = [
  {
    "a": "A B C D E",
    "b": "A:E A:C A:A",
    "want": "0 1 -"
  },
  {
    "a": "Z X X A",
    "b": "X:X Z:A Z:X",
    "want": "0 0 0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'sprouts-gaps: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('sprouts-gaps: public example passed');
