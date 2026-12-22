import assert from 'node:assert/strict';
import { decode } from './bent-trails-inputs.mjs';
import { calculate } from './bent-trails-engine.mjs';

const examples = [
  {
    "a": ".../.L./...",
    "b": "1 0 R",
    "want": "exit:-1,1:3"
  },
  {
    "a": "B./.L",
    "b": "0 0 D",
    "want": "exit:0,2:2"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'bent-trails: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('bent-trails: public example passed');
