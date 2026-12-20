import assert from 'node:assert/strict';
import { initial, change, visible } from './flannel-bundles-state.mjs';

const example = {
  "steps": [
    [
      "add",
      "8"
    ],
    [
      "pack",
      ""
    ],
    [
      "resize",
      "2"
    ],
    [
      "pack",
      ""
    ]
  ],
  "field": "packed",
  "value": "3"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('flannel-bundles: public example passed');
