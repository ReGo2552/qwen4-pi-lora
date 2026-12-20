import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "set",
      "8 2 2 -1"
    ],
    [
      "base",
      "3"
    ],
    [
      "down",
      ""
    ],
    [
      "down",
      ""
    ]
  ],
  "field": "mark",
  "value": "-1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('leaf-ladder: public example passed');
