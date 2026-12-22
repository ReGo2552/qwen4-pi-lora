import assert from 'node:assert/strict';
import { decode } from './ruby-span-inputs.mjs';
import { calculate } from './ruby-span-engine.mjs';

const examples = [
  {
    "a": "ta re mi za",
    "b": "2:A 1:B",
    "want": "A[ta+re] B[mi] _[za]"
  },
  {
    "a": "lo ka",
    "b": "-1:X *:Y 3:Z",
    "want": "Y[lo+ka]"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'ruby-span: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('ruby-span: public example passed');
