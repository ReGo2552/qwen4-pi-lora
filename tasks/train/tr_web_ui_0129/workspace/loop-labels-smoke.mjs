import assert from 'node:assert/strict';
import { initial, change, visible } from './loop-labels-state.mjs';

const example = {
  "steps": [
    [
      "record",
      "reed"
    ],
    [
      "arm",
      "C"
    ],
    [
      "punch",
      ""
    ]
  ],
  "field": "loops",
  "value": "reed/-/-"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('loop-labels: public example passed');
