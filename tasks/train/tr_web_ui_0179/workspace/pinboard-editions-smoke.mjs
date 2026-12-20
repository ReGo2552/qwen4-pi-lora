import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "edit",
      ""
    ],
    [
      "defer",
      ""
    ],
    [
      "edit",
      ""
    ],
    [
      "recall",
      ""
    ],
    [
      "panel",
      "Art"
    ],
    [
      "edit",
      ""
    ],
    [
      "print",
      ""
    ]
  ],
  "field": "editions",
  "value": "Art:1,Map:2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('pinboard-editions: public example passed');
