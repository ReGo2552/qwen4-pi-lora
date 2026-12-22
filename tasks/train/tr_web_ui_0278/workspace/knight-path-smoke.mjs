import assert from 'node:assert/strict';
import { decode } from './knight-path-inputs.mjs';
import { calculate } from './knight-path-engine.mjs';

const examples = [
  {
    "a": "5 5",
    "b": "0,0 1,2 0,0 2,1",
    "want": "2:1,2"
  },
  {
    "a": "4 4",
    "b": "-1,0 1,1",
    "want": "0:-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'knight-path: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('knight-path: public example passed');
