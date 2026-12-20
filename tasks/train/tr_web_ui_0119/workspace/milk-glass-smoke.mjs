import assert from 'node:assert/strict';
import { initial, change, visible } from './milk-glass-state.mjs';

const example = {
  "steps": [
    [
      "place",
      "oak"
    ],
    [
      "place",
      "bay"
    ],
    [
      "place",
      "ash"
    ],
    [
      "cap",
      "oak"
    ],
    [
      "slide",
      ""
    ]
  ],
  "field": "tray",
  "value": "[oak]/ash/bay"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('milk-glass: public example passed');
