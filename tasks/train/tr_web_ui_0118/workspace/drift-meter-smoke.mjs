import assert from 'node:assert/strict';
import { initial, change, visible } from './drift-meter-state.mjs';

const example = {
  "steps": [
    [
      "capture",
      "A"
    ],
    [
      "drift",
      "3"
    ],
    [
      "capture",
      "B"
    ],
    [
      "drift",
      "-2"
    ],
    [
      "capture",
      "A"
    ]
  ],
  "field": "span",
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
console.log('drift-meter: public example passed');
