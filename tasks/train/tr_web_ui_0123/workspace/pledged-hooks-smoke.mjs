import assert from 'node:assert/strict';
import { initial, change, visible } from './pledged-hooks-state.mjs';

const example = {
  "steps": [
    [
      "hang",
      "oak"
    ],
    [
      "clip",
      ""
    ],
    [
      "hang",
      "bay"
    ],
    [
      "shift",
      "C"
    ]
  ],
  "field": "L",
  "value": "bay"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('pledged-hooks: public example passed');
