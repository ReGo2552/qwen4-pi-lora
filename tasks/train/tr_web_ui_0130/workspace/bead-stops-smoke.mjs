import assert from 'node:assert/strict';
import { initial, change, visible } from './bead-stops-state.mjs';

const example = {
  "steps": [
    [
      "stop",
      "2"
    ],
    [
      "stop",
      "3"
    ],
    [
      "run",
      "left"
    ],
    [
      "run",
      "left"
    ]
  ],
  "field": "pos",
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
console.log('bead-stops: public example passed');
