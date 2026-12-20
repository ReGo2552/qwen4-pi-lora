import assert from 'node:assert/strict';
import { initial, change, visible } from './seat-sweep-state.mjs';

const example = {
  "steps": [
    [
      "pass",
      "N"
    ],
    [
      "pass",
      "N"
    ],
    [
      "pass",
      "S"
    ],
    [
      "pass",
      "W"
    ],
    [
      "round",
      ""
    ]
  ],
  "field": "visits",
  "value": "1/0/0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('seat-sweep: public example passed');
