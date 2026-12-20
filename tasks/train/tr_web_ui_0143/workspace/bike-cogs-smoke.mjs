import assert from 'node:assert/strict';
import { initial, change, visible } from './bike-cogs-state.mjs';

const example = {
  "steps": [
    [
      "predict",
      "easier"
    ],
    [
      "predict",
      "easier"
    ],
    [
      "accept",
      ""
    ]
  ],
  "field": "gear",
  "value": "15"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('bike-cogs: public example passed');
