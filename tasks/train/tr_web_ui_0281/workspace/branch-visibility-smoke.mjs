import assert from 'node:assert/strict';
import { decode } from './branch-visibility-inputs.mjs';
import { calculate } from './branch-visibility-engine.mjs';

const examples = [
  {
    "a": "page:0:keep menu:1:skip link:2:keep ad:1:prune sub:2:keep",
    "b": "page",
    "want": "page/link"
  },
  {
    "a": "root:0:keep a:1:keep x:2:keep b:1:keep",
    "b": "a",
    "want": "a/x"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'branch-visibility: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('branch-visibility: public example passed');
