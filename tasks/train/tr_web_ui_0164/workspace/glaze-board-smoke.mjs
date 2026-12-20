import assert from 'node:assert/strict';
import { initial, change, visible } from './glaze-board-state.mjs';

const example = {
  "steps": [
    [
      "place",
      "b"
    ],
    [
      "dip",
      "moss"
    ],
    [
      "fire",
      "b"
    ],
    [
      "dip",
      "grey"
    ]
  ],
  "field": "b",
  "value": "fired/moss"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('glaze-board: public example passed');
