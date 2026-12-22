import assert from 'node:assert/strict';
import { decode } from './stop-holes-inputs.mjs';
import { calculate } from './stop-holes-engine.mjs';

const examples = [
  {
    "a": "4 9 2",
    "b": "open:5 cap:2 open:-2",
    "want": "1 14 4"
  },
  {
    "a": "5 3",
    "b": "cap:10 cap:-1",
    "want": "2 8"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'stop-holes: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('stop-holes: public example passed');
