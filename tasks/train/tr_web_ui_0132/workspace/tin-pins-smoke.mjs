import assert from 'node:assert/strict';
import { initial, change, visible } from './tin-pins-state.mjs';

const example = {
  "steps": [
    [
      "load",
      "bee"
    ],
    [
      "side",
      "right"
    ],
    [
      "load",
      "bee"
    ],
    [
      "strike",
      ""
    ]
  ],
  "field": "pins",
  "value": "bee/bee"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('tin-pins: public example passed');
