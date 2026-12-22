import assert from 'node:assert/strict';
import { decode } from './seam-map-inputs.mjs';
import { calculate } from './seam-map-engine.mjs';

const examples = [
  {
    "a": "170:0 -150:8",
    "b": "180",
    "want": "170.0,0.0 180.0,2.0/-180.0,2.0 -150.0,8.0"
  },
  {
    "a": "370:0 390:4",
    "b": "180",
    "want": "10.0,0.0 30.0,4.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'seam-map: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('seam-map: public example passed');
