import assert from 'node:assert/strict';
import { decode } from './rollup-box-inputs.mjs';
import { calculate } from './rollup-box-engine.mjs';

const examples = [
  {
    "a": "X:0:2:2 Y:1:4:2 Z:1:9:1",
    "b": "2 1",
    "want": "Y.2 Z.1"
  },
  {
    "a": "A:0:4:2 B:4:6:1",
    "b": "4 4",
    "want": "B.1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'rollup-box: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('rollup-box: public example passed');
