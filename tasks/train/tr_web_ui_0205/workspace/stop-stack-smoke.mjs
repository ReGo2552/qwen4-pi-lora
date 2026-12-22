import assert from 'node:assert/strict';
import { decode } from './stop-stack-inputs.mjs';
import { calculate } from './stop-stack-engine.mjs';

const examples = [
  {
    "a": "0:0 4:8 4:20 6:40",
    "b": "0 2 4 5 7",
    "want": "0 4 20 30 40"
  },
  {
    "a": "0:0 6:60 3:90 10:100",
    "b": "6 8 10",
    "want": "90 95 100"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'stop-stack: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('stop-stack: public example passed');
