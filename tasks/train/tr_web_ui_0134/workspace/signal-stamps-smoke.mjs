import assert from 'node:assert/strict';
import { initial, change, visible } from './signal-stamps-state.mjs';

const example = {
  "steps": [
    [
      "seen",
      "A"
    ],
    [
      "seen",
      "B"
    ],
    [
      "seen",
      "A"
    ],
    [
      "seen",
      "C"
    ],
    [
      "cross",
      "A"
    ]
  ],
  "field": "route",
  "value": "A>B>C"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('signal-stamps: public example passed');
