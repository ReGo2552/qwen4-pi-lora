import assert from 'node:assert/strict';
import { decode } from './ink-ceiling-inputs.mjs';
import { calculate } from './ink-ceiling-engine.mjs';

const examples = [
  {
    "a": "60,20,20,40 10,20,10,5",
    "b": "90",
    "want": "30.0,10.0,10.0,40.0/10.0,20.0,10.0,5.0"
  },
  {
    "a": "0,0,0,80",
    "b": "50",
    "want": "0.0,0.0,0.0,50.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'ink-ceiling: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('ink-ceiling: public example passed');
