import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "tap",
      "L"
    ],
    [
      "tap",
      "L"
    ],
    [
      "tap",
      "R"
    ],
    [
      "tap",
      "R"
    ],
    [
      "tap",
      "L"
    ]
  ],
  "field": "duos",
  "value": "LR/RL"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('floor-taps: public example passed');
