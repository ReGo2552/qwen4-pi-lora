import assert from 'node:assert/strict';
import { initial, change, visible } from './crossfade-list-state.mjs';

const example = {
  "steps": [
    [
      "track",
      "9"
    ],
    [
      "track",
      "2"
    ],
    [
      "seam",
      "0"
    ]
  ],
  "field": "total",
  "value": "11"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('crossfade-list: public example passed');
