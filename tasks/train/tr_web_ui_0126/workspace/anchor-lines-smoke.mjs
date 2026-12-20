import assert from 'node:assert/strict';
import { initial, change, visible } from './anchor-lines-state.mjs';

const example = {
  "steps": [
    [
      "tie",
      "sun"
    ],
    [
      "mark",
      ""
    ],
    [
      "tie",
      "sun"
    ],
    [
      "trim",
      ""
    ],
    [
      "trim",
      ""
    ]
  ],
  "field": "tail",
  "value": "sun"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('anchor-lines: public example passed');
