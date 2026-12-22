import assert from 'node:assert/strict';
import { decode } from './shrink-floor-inputs.mjs';
import { calculate } from './shrink-floor-engine.mjs';

const examples = [
  {
    "a": "100:80:1 100:0:1",
    "b": "100",
    "want": "80.0 20.0"
  },
  {
    "a": "80:0:1 20:0:1",
    "b": "50",
    "want": "40.0 10.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'shrink-floor: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('shrink-floor: public example passed');
