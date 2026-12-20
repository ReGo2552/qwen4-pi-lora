import assert from 'node:assert/strict';
import { initial, change, visible } from './postmark-ink-state.mjs';

const example = {
  "steps": [
    [
      "mask",
      "sand"
    ],
    [
      "advance",
      "2"
    ]
  ],
  "field": "at",
  "value": "coal"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('postmark-ink: public example passed');
