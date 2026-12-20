import assert from 'node:assert/strict';
import { initial, change, visible } from './margin-flags-state.mjs';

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
      "stitch",
      ""
    ],
    [
      "left",
      "oak"
    ],
    [
      "right",
      "bay"
    ],
    [
      "stitch",
      ""
    ]
  ],
  "field": "hands",
  "value": "oak/bay"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('margin-flags: public example passed');
