import assert from 'node:assert/strict';
import { decode } from './texture-wrap-inputs.mjs';
import { calculate } from './texture-wrap-engine.mjs';

const examples = [
  {
    "a": "a b c",
    "b": "mirror -1 0 2 3 4 5 6",
    "want": "a/a/c/c/b/a/a"
  },
  {
    "a": "a b c",
    "b": "repeat -1 3 4",
    "want": "c/a/b"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'texture-wrap: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('texture-wrap: public example passed');
