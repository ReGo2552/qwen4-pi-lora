import assert from 'node:assert/strict';
import { initial, change, visible } from './paste-up-state.mjs';

const example = {
  "steps": [
    [
      "dab",
      "red"
    ],
    [
      "position",
      "4"
    ],
    [
      "freeze",
      ""
    ],
    [
      "position",
      "0"
    ],
    [
      "dab",
      "ink"
    ],
    [
      "position",
      "4"
    ]
  ],
  "field": "output",
  "value": "ink"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('paste-up: public example passed');
