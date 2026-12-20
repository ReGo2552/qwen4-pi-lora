import assert from 'node:assert/strict';
import { initial, change, visible } from './index-fingers-state.mjs';

const example = {
  "steps": [
    [
      "spread",
      "bay"
    ],
    [
      "fold",
      "bay"
    ],
    [
      "spread",
      "bay"
    ]
  ],
  "field": "trail",
  "value": "bay>bay"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('index-fingers: public example passed');
