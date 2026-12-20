import assert from 'node:assert/strict';
import { initial, change, visible } from './courier-lap-state.mjs';

const example = {
  "steps": [
    [
      "roll",
      "3"
    ],
    [
      "roll",
      "3"
    ]
  ],
  "field": "square",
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
console.log('courier-lap: public example passed');
