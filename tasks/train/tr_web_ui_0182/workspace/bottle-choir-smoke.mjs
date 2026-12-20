import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "fetch",
      "tall"
    ],
    [
      "put",
      "2"
    ],
    [
      "fetch",
      "round"
    ],
    [
      "put",
      "2"
    ]
  ],
  "field": "hand",
  "value": "tall"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('bottle-choir: public example passed');
