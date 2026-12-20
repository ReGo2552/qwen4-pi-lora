import assert from 'node:assert/strict';
import { initial, change, visible } from './caption-ledger-state.mjs';

const example = {
  "steps": [
    [
      "push",
      "11"
    ],
    [
      "fit",
      "3"
    ]
  ],
  "field": "rows",
  "value": "3,3,3,2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('caption-ledger: public example passed');
