import assert from 'node:assert/strict';
import { initial, change, visible } from './face-index-state.mjs';

const example = {
  "steps": [
    [
      "mark",
      ""
    ],
    [
      "go",
      "2"
    ],
    [
      "mark",
      ""
    ],
    [
      "rub",
      ""
    ]
  ],
  "field": "marks",
  "value": "-"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('face-index: public example passed');
