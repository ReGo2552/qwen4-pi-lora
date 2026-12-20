import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "feed",
      "R"
    ],
    [
      "feed",
      "B"
    ],
    [
      "feed",
      "G"
    ],
    [
      "feed",
      "R"
    ],
    [
      "divide",
      "2"
    ]
  ],
  "field": "batches",
  "value": "RB/GR"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('ribbon-category: public example passed');
