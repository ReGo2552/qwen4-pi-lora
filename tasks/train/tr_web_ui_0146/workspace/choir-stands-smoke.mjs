import assert from 'node:assert/strict';
import { initial, change, visible } from './choir-stands-state.mjs';

const example = {
  "steps": [
    [
      "place",
      "2"
    ],
    [
      "place",
      "3"
    ],
    [
      "nudge",
      "2"
    ]
  ],
  "field": "marks",
  "value": "2,3"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('choir-stands: public example passed');
