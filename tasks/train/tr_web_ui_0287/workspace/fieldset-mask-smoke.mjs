import assert from 'node:assert/strict';
import { decode } from './fieldset-mask-inputs.mjs';
import { calculate } from './fieldset-mask-engine.mjs';

const examples = [
  {
    "a": "f:off g:on",
    "b": "a:f:first:on b:f:later:on c:g:body:off d:h:body:on",
    "want": "a d"
  },
  {
    "a": "q:off",
    "b": "k:q:first:off x:q:body:on",
    "want": "-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'fieldset-mask: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('fieldset-mask: public example passed');
