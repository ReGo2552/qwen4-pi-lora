import assert from 'node:assert/strict';
import { initial, change, visible } from './venue-pass-state.mjs';

const example = {
  "steps": [
    [
      "insert",
      ""
    ],
    [
      "listen",
      "4"
    ],
    [
      "eject",
      ""
    ]
  ],
  "field": "archive",
  "value": "-"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('venue-pass: public example passed');
