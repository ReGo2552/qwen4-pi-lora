import assert from 'node:assert/strict';
import { initial, change, visible } from './sleeve-index-state.mjs';

const example = {
  "steps": [
    [
      "lift",
      "blue"
    ],
    [
      "tuck",
      "gold"
    ]
  ],
  "field": "stack",
  "value": "red/gold/blue/ash"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('sleeve-index: public example passed');
