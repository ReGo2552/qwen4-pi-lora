import assert from 'node:assert/strict';
import { initial, change, visible } from './quiet-brass-state.mjs';

const example = {
  "steps": [
    [
      "mark",
      "da"
    ],
    [
      "rest",
      ""
    ],
    [
      "switch",
      "tenor"
    ],
    [
      "reopen",
      ""
    ]
  ],
  "field": "current",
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
console.log('quiet-brass: public example passed');
