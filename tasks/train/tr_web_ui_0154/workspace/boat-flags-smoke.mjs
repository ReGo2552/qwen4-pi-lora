import assert from 'node:assert/strict';
import { initial, change, visible } from './boat-flags-state.mjs';

const example = {
  "steps": [
    [
      "hoist",
      "A"
    ],
    [
      "acknowledge",
      ""
    ],
    [
      "hoist",
      "A"
    ],
    [
      "acknowledge",
      ""
    ]
  ],
  "field": "book",
  "value": "A"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('boat-flags: public example passed');
