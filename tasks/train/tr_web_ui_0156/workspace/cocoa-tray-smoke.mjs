import assert from 'node:assert/strict';
import { initial, change, visible } from './cocoa-tray-state.mjs';

const example = {
  "steps": [
    [
      "fill",
      "2"
    ],
    [
      "break",
      "2"
    ]
  ],
  "field": "filled",
  "value": "2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('cocoa-tray: public example passed');
