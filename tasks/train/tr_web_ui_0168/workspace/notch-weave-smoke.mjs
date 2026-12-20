import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "pass",
      ""
    ],
    [
      "pick",
      "ink"
    ],
    [
      "pick",
      "cream"
    ],
    [
      "pass",
      ""
    ]
  ],
  "field": "changeovers",
  "value": "1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('notch-weave: public example passed');
