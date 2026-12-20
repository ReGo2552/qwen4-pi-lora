import assert from 'node:assert/strict';
import { initial, change, visible } from './seam-witness-state.mjs';

const example = {
  "steps": [
    [
      "burnish",
      ""
    ],
    [
      "pass",
      ""
    ],
    [
      "press",
      "firm"
    ],
    [
      "burnish",
      ""
    ],
    [
      "press",
      "soft"
    ],
    [
      "burnish",
      ""
    ]
  ],
  "field": "seams",
  "value": "0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('seam-witness: public example passed');
