import assert from 'node:assert/strict';
import { initial, change, visible } from './moth-lamp-state.mjs';

const example = {
  "steps": [
    [
      "shade",
      ""
    ],
    [
      "expose",
      "3"
    ],
    [
      "expose",
      "1"
    ],
    [
      "seal",
      ""
    ]
  ],
  "field": "frames",
  "value": "4/1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('moth-lamp: public example passed');
