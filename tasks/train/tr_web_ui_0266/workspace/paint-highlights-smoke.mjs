import assert from 'node:assert/strict';
import { decode } from './paint-highlights-inputs.mjs';
import { calculate } from './paint-highlights-engine.mjs';

const examples = [
  {
    "a": "set:a:1 set:b:1 set:a:1 set:c:-1",
    "b": "b a a c",
    "want": "c a b"
  },
  {
    "a": "set:a:0 set:b:0 del:a set:a:0",
    "b": "a b",
    "want": "b a"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'paint-highlights: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('paint-highlights: public example passed');
