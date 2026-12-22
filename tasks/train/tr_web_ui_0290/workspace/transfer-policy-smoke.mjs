import assert from 'node:assert/strict';
import { decode } from './transfer-policy-inputs.mjs';
import { calculate } from './transfer-policy-engine.mjs';

const examples = [
  {
    "a": "copyMove",
    "b": "move+copy>auto link>copy copy+link>move",
    "want": "move none none"
  },
  {
    "a": "uninitialized",
    "b": "link+copy>auto copy>copy none>auto",
    "want": "link copy none"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'transfer-policy: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('transfer-policy: public example passed');
