import assert from 'node:assert/strict';
import { initial, change, visible } from './witness-marks-state.mjs';

const example = {
  "steps": [
    [
      "cross",
      ""
    ],
    [
      "move",
      "4"
    ],
    [
      "cross",
      ""
    ],
    [
      "move",
      "-2"
    ],
    [
      "snap",
      ""
    ]
  ],
  "field": "reading",
  "value": "0/0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('witness-marks: public example passed');
