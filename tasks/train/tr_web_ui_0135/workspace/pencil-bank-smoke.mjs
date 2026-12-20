import assert from 'node:assert/strict';
import { initial, change, visible } from './pencil-bank-state.mjs';

const example = {
  "steps": [
    [
      "compare",
      ""
    ],
    [
      "swap",
      "fog"
    ],
    [
      "pick",
      "fog"
    ]
  ],
  "field": "gap",
  "value": "4"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('pencil-bank: public example passed');
