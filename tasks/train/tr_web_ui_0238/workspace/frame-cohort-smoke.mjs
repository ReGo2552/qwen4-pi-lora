import assert from 'node:assert/strict';
import { decode } from './frame-cohort-inputs.mjs';
import { calculate } from './frame-cohort-engine.mjs';

const examples = [
  {
    "a": "a a",
    "b": "when:a>b when:a>c tick cancel:c tick tick",
    "want": "a,a/b,b/-"
  },
  {
    "a": "seed",
    "b": "when:seed>x when:seed>y tick tick",
    "want": "seed/x,y"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'frame-cohort: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('frame-cohort: public example passed');
