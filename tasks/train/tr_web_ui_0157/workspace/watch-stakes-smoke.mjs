import assert from 'node:assert/strict';
import { initial, change, visible } from './watch-stakes-state.mjs';

const example = {
  "steps": [
    [
      "step",
      "up"
    ],
    [
      "peak",
      "x"
    ],
    [
      "step",
      "down"
    ],
    [
      "peak",
      "x"
    ]
  ],
  "field": "horizon",
  "value": "0"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('watch-stakes: public example passed');
