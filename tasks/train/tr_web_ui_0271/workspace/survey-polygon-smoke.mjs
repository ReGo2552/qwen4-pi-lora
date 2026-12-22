import assert from 'node:assert/strict';
import { decode } from './survey-polygon-inputs.mjs';
import { calculate } from './survey-polygon-engine.mjs';

const examples = [
  {
    "a": "0,0 0,4 4,4 4,0 / 1,1 2,1 2,2 1,2",
    "b": "2",
    "want": "60.0"
  },
  {
    "a": "0,0 2,0 0,3",
    "b": "1",
    "want": "3.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'survey-polygon: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('survey-polygon: public example passed');
