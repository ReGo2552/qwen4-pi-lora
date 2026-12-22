import assert from 'node:assert/strict';
import { decode } from './option-groups-inputs.mjs';
import { calculate } from './option-groups-engine.mjs';

const examples = [
  {
    "a": "option:a group:red option:b option:b group:blue option:c",
    "b": "c b a / blue",
    "want": "a,b,b"
  },
  {
    "a": "disabled:a option:b",
    "b": "a /",
    "want": "-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'option-groups: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('option-groups: public example passed');
