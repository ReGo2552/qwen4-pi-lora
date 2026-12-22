import assert from 'node:assert/strict';
import { decode } from './pixel-aspect-inputs.mjs';
import { calculate } from './pixel-aspect-engine.mjs';

const examples = [
  {
    "a": "720 576",
    "b": "16:15 300",
    "want": "400x300"
  },
  {
    "a": "5 4",
    "b": "1:1 4",
    "want": "6x4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pixel-aspect: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pixel-aspect: public example passed');
