import assert from 'node:assert/strict';
import { initial, change, visible } from './weft-window-state.mjs';

const example = {
  "steps": [
    [
      "feed",
      "tan"
    ],
    [
      "mode",
      "marked"
    ],
    [
      "feed",
      "tan"
    ],
    [
      "compact",
      ""
    ]
  ],
  "field": "size",
  "value": "2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('weft-window: public example passed');
