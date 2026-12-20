import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "slot",
      "a"
    ],
    [
      "eye",
      "detail"
    ],
    [
      "slot",
      "b"
    ]
  ],
  "field": "compare",
  "value": "1:4"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('telescope-box: public example passed');
