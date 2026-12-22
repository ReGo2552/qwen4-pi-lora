import assert from 'node:assert/strict';
import { decode } from './focus-fallback-inputs.mjs';
import { calculate } from './focus-fallback-engine.mjs';

const examples = [
  {
    "a": "a a b c",
    "b": "open:b open:c close close",
    "want": "b a"
  },
  {
    "a": "b a b c",
    "b": "open:c hide:b close",
    "want": "a"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'focus-fallback: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('focus-fallback: public example passed');
