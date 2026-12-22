import assert from 'node:assert/strict';
import { decode } from './radiotext-panel-inputs.mjs';
import { calculate } from './radiotext-panel-engine.mjs';

const examples = [
  {
    "a": "4",
    "b": "a/1:VE A/2:#_ a/0:WA B/1:T# b/0:NE",
    "want": "-/-/WAVE/-/NET"
  },
  {
    "a": "3",
    "b": "A/0:GO A/1:#_ A/1:ES A/2:#_",
    "want": "-/GO/GO/GOES"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'radiotext-panel: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('radiotext-panel: public example passed');
