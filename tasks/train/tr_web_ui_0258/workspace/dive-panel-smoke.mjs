import assert from 'node:assert/strict';
import { decode } from './dive-panel-inputs.mjs';
import { calculate } from './dive-panel-engine.mjs';

const examples = [
  {
    "a": "10 9 10 99 10",
    "b": "20 1",
    "want": "6.00"
  },
  {
    "a": "50 50 50",
    "b": "30 0",
    "want": "45.00"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'dive-panel: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('dive-panel: public example passed');
