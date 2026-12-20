import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "expected",
      "10"
    ],
    [
      "actual",
      "7"
    ],
    [
      "expected",
      "10"
    ],
    [
      "actual",
      "9"
    ]
  ],
  "field": "correction",
  "value": "2.0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('pinch-roller: public example passed');
