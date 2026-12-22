import assert from 'node:assert/strict';
import { decode } from './dormie-card-inputs.mjs';
import { calculate } from './dormie-card-engine.mjs';

const examples = [
  {
    "a": "4",
    "b": "2:10 3:6 6:2",
    "want": "3:1:live"
  },
  {
    "a": "3",
    "b": "2:3 2:3 8:1",
    "want": "2:2:A"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'dormie-card: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('dormie-card: public example passed');
