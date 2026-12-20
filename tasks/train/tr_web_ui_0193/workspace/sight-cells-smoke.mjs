import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "left",
      "oak"
    ],
    [
      "right",
      "bay"
    ],
    [
      "pair",
      ""
    ],
    [
      "left",
      "bay"
    ],
    [
      "right",
      "oak"
    ],
    [
      "pair",
      ""
    ]
  ],
  "field": "pairs",
  "value": "bay/oak:2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('sight-cells: public example passed');
