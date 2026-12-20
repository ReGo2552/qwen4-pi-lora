import assert from 'node:assert/strict';
import { initial, change, visible } from './blind-flight-state.mjs';

const example = {
  "steps": [
    [
      "deal",
      "AAB"
    ],
    [
      "choose",
      "3"
    ],
    [
      "reveal",
      ""
    ],
    [
      "reveal",
      ""
    ]
  ],
  "field": "score",
  "value": "1/1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('blind-flight: public example passed');
