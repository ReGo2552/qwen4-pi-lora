import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "load",
      "3"
    ],
    [
      "load",
      "2"
    ],
    [
      "load",
      "4"
    ],
    [
      "load",
      "1"
    ],
    [
      "undo",
      ""
    ]
  ],
  "field": "used",
  "value": "2/3/0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('paper-barge: public example passed');
