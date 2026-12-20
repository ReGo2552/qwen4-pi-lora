import assert from 'node:assert/strict';
import { initial, change, visible } from './badge-matrix-state.mjs';

const example = {
  "steps": [
    [
      "punch",
      "1"
    ],
    [
      "stack",
      ""
    ],
    [
      "punch",
      "3"
    ],
    [
      "unstack",
      ""
    ]
  ],
  "field": "open",
  "value": "3"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('badge-matrix: public example passed');
