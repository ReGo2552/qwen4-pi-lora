import assert from 'node:assert/strict';
import { decode } from './gutter-view-inputs.mjs';
import { calculate } from './gutter-view-engine.mjs';

const examples = [
  {
    "a": "300 12 0",
    "b": "stable both",
    "want": "12:288"
  },
  {
    "a": "300 12 0",
    "b": "auto both",
    "want": "0:300"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'gutter-view: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('gutter-view: public example passed');
