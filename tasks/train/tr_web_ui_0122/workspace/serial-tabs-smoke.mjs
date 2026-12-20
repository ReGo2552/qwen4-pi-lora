import assert from 'node:assert/strict';
import { initial, change, visible } from './serial-tabs-state.mjs';

const example = {
  "steps": [
    [
      "issue",
      "rose"
    ],
    [
      "retract",
      ""
    ],
    [
      "issue",
      "rose"
    ]
  ],
  "field": "roll",
  "value": "rose/2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('serial-tabs: public example passed');
