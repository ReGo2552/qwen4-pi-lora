import assert from 'node:assert/strict';
import { decode } from './map-hit-order-inputs.mjs';
import { calculate } from './map-hit-order-engine.mjs';

const examples = [
  {
    "a": "wide:4,0,0,4 small:1,1,2,2",
    "b": "1,1 0,4 7,7",
    "want": "wide wide background"
  },
  {
    "a": "left:0,0,3,3 right:3,0,6,3",
    "b": "3,2 5,2",
    "want": "left right"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'map-hit-order: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('map-hit-order: public example passed');
