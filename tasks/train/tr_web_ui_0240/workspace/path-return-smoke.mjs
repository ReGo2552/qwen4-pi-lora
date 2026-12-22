import assert from 'node:assert/strict';
import { decode } from './path-return-inputs.mjs';
import { calculate } from './path-return-engine.mjs';

const examples = [
  {
    "a": "0 0",
    "b": "M:4,2 h:-2 v:3 z l:1,-1",
    "want": "4,2 2,2 2,5 4,2 5,1"
  },
  {
    "a": "1 1",
    "b": "l:2,3 z h:1",
    "want": "3,4 1,1 2,1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'path-return: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('path-return: public example passed');
