import assert from 'node:assert/strict';
import { decode } from './stacking-siblings-inputs.mjs';
import { calculate } from './stacking-siblings-engine.mjs';

const examples = [
  {
    "a": "A:0 B:1",
    "b": "B/out:0 A/mark:4 A/wash:-9",
    "want": "wash/mark/out"
  },
  {
    "a": "A:2 B:-1 C:2",
    "b": "C/top:0 B/back:80 A/left:6 A/right:6",
    "want": "back/left/right/top"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'stacking-siblings: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('stacking-siblings: public example passed');
