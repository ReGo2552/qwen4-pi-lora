import assert from 'node:assert/strict';
import { decode } from './breaker-serve-inputs.mjs';
import { calculate } from './breaker-serve-engine.mjs';

const examples = [
  {
    "a": "A",
    "b": "1 2 3 4 5 6",
    "want": "AR BL BR AL AR BL"
  },
  {
    "a": "B",
    "b": "0 3 7",
    "want": "- AR AR"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'breaker-serve: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('breaker-serve: public example passed');
