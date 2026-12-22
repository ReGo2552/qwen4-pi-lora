import assert from 'node:assert/strict';
import { decode } from './header-scope-inputs.mjs';
import { calculate } from './header-scope-engine.mjs';

const examples = [
  {
    "a": "rg:Morning:r0,r1 c:Width:c0 r:Desk:r1 cg:Size:c0,c1",
    "b": "r1/c0 r0/c1 r1/c0>Width,Width,Desk",
    "want": "Morning+Width+Desk+Size Morning+Size Width+Desk"
  },
  {
    "a": "c:Mark:c0 rg:North:a,b",
    "b": "a/c0>unknown a/c0> b/c0",
    "want": "- - Mark+North"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'header-scope: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('header-scope: public example passed');
