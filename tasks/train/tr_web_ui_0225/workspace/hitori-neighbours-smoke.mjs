import assert from 'node:assert/strict';
import { decode } from './hitori-neighbours-inputs.mjs';
import { calculate } from './hitori-neighbours-engine.mjs';

const examples = [
  {
    "a": "112/123/232",
    "b": "1,1 1,2",
    "want": "4:1"
  },
  {
    "a": "12/12",
    "b": "0,0 0,0 0,2 0,3",
    "want": "1:0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'hitori-neighbours: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('hitori-neighbours: public example passed');
