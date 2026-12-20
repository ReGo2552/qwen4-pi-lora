import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "aim",
      "3,5"
    ],
    [
      "zoom",
      ""
    ],
    [
      "stamp",
      ""
    ],
    [
      "zoom",
      ""
    ]
  ],
  "field": "marks",
  "value": "2,4"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('museum-loupe: public example passed');
