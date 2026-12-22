import assert from 'node:assert/strict';
import { decode } from './matrix-stack-inputs.mjs';
import { calculate } from './matrix-stack-engine.mjs';

const examples = [
  {
    "a": "1 2",
    "b": "s:2,3 save t:-1,2 mark restore mark",
    "want": "0,12 2,6"
  },
  {
    "a": "0 0",
    "b": "restore t:4,-1 mark",
    "want": "4,-1"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'matrix-stack: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('matrix-stack: public example passed');
