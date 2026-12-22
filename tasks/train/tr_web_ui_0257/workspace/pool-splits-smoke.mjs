import assert from 'node:assert/strict';
import { decode } from './pool-splits-inputs.mjs';
import { calculate } from './pool-splits-engine.mjs';

const examples = [
  {
    "a": "5123 10120 14999",
    "b": "2 1 4",
    "want": "49.97 51.23 _"
  },
  {
    "a": "999 2000",
    "b": "0 2 2",
    "want": "_ 10.01 10.01"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pool-splits: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pool-splits: public example passed');
