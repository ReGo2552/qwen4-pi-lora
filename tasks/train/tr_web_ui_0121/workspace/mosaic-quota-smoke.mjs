import assert from 'node:assert/strict';
import { initial, change, visible } from './mosaic-quota-state.mjs';

const example = {
  "steps": [
    [
      "drop",
      "plum"
    ],
    [
      "cup",
      "eye"
    ],
    [
      "drop",
      "sky"
    ],
    [
      "drop",
      "sky"
    ],
    [
      "drop",
      "lime"
    ],
    [
      "borrow",
      ""
    ]
  ],
  "field": "rim",
  "value": "plum"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('mosaic-quota: public example passed');
