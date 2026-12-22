import assert from 'node:assert/strict';
import { decode } from './core-fragments-inputs.mjs';
import { calculate } from './core-fragments-engine.mjs';

const examples = [
  {
    "a": "10:6 8:5",
    "b": "0 5 6 10 11",
    "want": "0 5 10 14 -"
  },
  {
    "a": "5:0 6:2 3:2",
    "b": "-1 0 1 2 3",
    "want": "- 5 6 11 12"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'core-fragments: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('core-fragments: public example passed');
