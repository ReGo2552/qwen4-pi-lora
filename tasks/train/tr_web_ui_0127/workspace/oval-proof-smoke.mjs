import assert from 'node:assert/strict';
import { initial, change, visible } from './oval-proof-state.mjs';

const example = {
  "steps": [
    [
      "couple",
      ""
    ],
    [
      "turn",
      "3"
    ]
  ],
  "field": "outer",
  "value": "9"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('oval-proof: public example passed');
