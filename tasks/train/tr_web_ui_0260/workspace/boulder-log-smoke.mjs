import assert from 'node:assert/strict';
import { decode } from './boulder-log-inputs.mjs';
import { calculate } from './boulder-log-engine.mjs';

const examples = [
  {
    "a": "a b",
    "b": "a:- a:Z b:T a:T",
    "want": "2:2:4:3"
  },
  {
    "a": "a",
    "b": "z:T a:- a:T",
    "want": "1:1:2:2"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'boulder-log: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('boulder-log: public example passed');
