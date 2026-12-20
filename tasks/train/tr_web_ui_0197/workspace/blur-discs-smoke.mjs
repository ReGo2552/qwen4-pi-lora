import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "measure",
      "20"
    ],
    [
      "measure",
      "40"
    ],
    [
      "measure",
      "39"
    ],
    [
      "reject",
      "middle"
    ],
    [
      "restore",
      ""
    ]
  ],
  "field": "working",
  "value": "40,20,39"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('blur-discs: public example passed');
