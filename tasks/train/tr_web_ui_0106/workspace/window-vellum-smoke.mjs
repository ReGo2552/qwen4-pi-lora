import assert from 'node:assert/strict';
import { initial, change, visible } from './window-vellum-state.mjs';

const example = {
  "steps": [
    [
      "lay",
      "reed"
    ],
    [
      "lay",
      "fan"
    ],
    [
      "peel",
      ""
    ]
  ],
  "field": "visible",
  "value": "reed"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('window-vellum: public example passed');
