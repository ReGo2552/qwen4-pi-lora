import assert from 'node:assert/strict';
import { initial, change, visible } from './recipe-slips-state.mjs';

const example = {
  "steps": [
    [
      "teach",
      ""
    ],
    [
      "revise",
      ""
    ],
    [
      "teach",
      ""
    ]
  ],
  "field": "card",
  "value": "A:current"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('recipe-slips: public example passed');
