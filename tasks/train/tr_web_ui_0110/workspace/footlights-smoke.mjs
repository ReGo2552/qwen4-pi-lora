import assert from 'node:assert/strict';
import { initial, change, visible } from './footlights-state.mjs';

const example = {
  "steps": [
    [
      "set",
      "4"
    ],
    [
      "shift",
      "right"
    ]
  ],
  "field": "lamps",
  "value": "00000"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('footlights: public example passed');
