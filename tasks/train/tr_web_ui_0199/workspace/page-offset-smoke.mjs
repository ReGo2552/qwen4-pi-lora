import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "place",
      "9"
    ],
    [
      "place",
      "11"
    ],
    [
      "place",
      "10"
    ]
  ],
  "field": "ranges",
  "value": "0:9/10:20"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('page-offset: public example passed');
