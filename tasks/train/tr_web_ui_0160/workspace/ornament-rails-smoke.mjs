import assert from 'node:assert/strict';
import { initial, change, visible } from './ornament-rails-state.mjs';

const example = {
  "steps": [
    [
      "bead",
      "1"
    ],
    [
      "bead",
      "3"
    ],
    [
      "mirror",
      ""
    ]
  ],
  "field": "rail",
  "value": "red . . red"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('ornament-rails: public example passed');
