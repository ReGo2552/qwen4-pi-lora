import assert from 'node:assert/strict';
import { decode } from './scroll-snap-inputs.mjs';
import { calculate } from './scroll-snap-engine.mjs';

const examples = [
  {
    "a": "100 10 20 400",
    "b": "90:30:center 290:20:end 398:4:start",
    "want": "60.0 230.0 300.0"
  },
  {
    "a": "80 5 5 80",
    "b": "70:9:start",
    "want": "0.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'scroll-snap: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('scroll-snap: public example passed');
