import assert from 'node:assert/strict';
import { initial, change, visible } from './print-envelope-state.mjs';

const example = {
  "steps": [
    [
      "allocate",
      "blue"
    ],
    [
      "unpack",
      ""
    ]
  ],
  "field": "stock",
  "value": "2/1/3"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('print-envelope: public example passed');
