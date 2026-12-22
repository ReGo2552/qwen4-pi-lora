import assert from 'node:assert/strict';
import { decode } from './preferred-column-inputs.mjs';
import { calculate } from './preferred-column-engine.mjs';

const examples = [
  {
    "a": "abcdef/x/abcdef",
    "b": "5 D D",
    "want": "1:1 2:5"
  },
  {
    "a": "abcd//zzzz",
    "b": "3 D R D",
    "want": "1:0 1:0 2:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'preferred-column: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('preferred-column: public example passed');
