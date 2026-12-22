import assert from 'node:assert/strict';
import { decode } from './lantern-caves-inputs.mjs';
import { calculate } from './lantern-caves-engine.mjs';

const examples = [
  {
    "a": ".../.#./...",
    "b": "0,0 0,2 0,0",
    "want": "7:1"
  },
  {
    "a": ".1./...",
    "b": "0,1 0,0",
    "want": "2:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'lantern-caves: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('lantern-caves: public example passed');
