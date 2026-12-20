import assert from 'node:assert/strict';
import { initial, change, visible } from './paper-domes-state.mjs';

const example = {
  "steps": [
    [
      "pin",
      "C"
    ],
    [
      "tension",
      "A"
    ],
    [
      "level",
      ""
    ]
  ],
  "field": "levels",
  "value": "1/1/0/1"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('paper-domes: public example passed');
