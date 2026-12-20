import assert from 'node:assert/strict';
import { initial, change, visible } from './potter-bats-state.mjs';

const example = {
  "steps": [
    [
      "new",
      "cup"
    ],
    [
      "bat",
      "square"
    ],
    [
      "day",
      ""
    ],
    [
      "bat",
      "round"
    ]
  ],
  "field": "ware",
  "value": "cup:1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('potter-bats: public example passed');
