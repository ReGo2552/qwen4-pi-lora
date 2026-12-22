import assert from 'node:assert/strict';
import { decode } from './cloud-ceiling-inputs.mjs';
import { calculate } from './cloud-ceiling-engine.mjs';

const examples = [
  {
    "a": "OVC:100 FEW:004 BKN:020",
    "b": "640",
    "want": "2000/2640"
  },
  {
    "a": "VV:000 SCT:010",
    "b": "200",
    "want": "0/200"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'cloud-ceiling: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('cloud-ceiling: public example passed');
