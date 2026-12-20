import assert from 'node:assert/strict';
import { initial, change, visible } from './mixer-notches-state.mjs';

const example = {
  "steps": [
    [
      "drag",
      "8.5"
    ],
    [
      "release",
      ""
    ]
  ],
  "field": "fixed",
  "value": "10"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('mixer-notches: public example passed');
