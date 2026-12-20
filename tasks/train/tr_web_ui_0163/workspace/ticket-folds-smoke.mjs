import assert from 'node:assert/strict';
import { initial, change, visible } from './ticket-folds-state.mjs';

const example = {
  "steps": [
    [
      "tear",
      "3"
    ],
    [
      "edge",
      "right"
    ],
    [
      "tear",
      "3"
    ],
    [
      "tear",
      "3"
    ]
  ],
  "field": "left",
  "value": "0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('ticket-folds: public example passed');
