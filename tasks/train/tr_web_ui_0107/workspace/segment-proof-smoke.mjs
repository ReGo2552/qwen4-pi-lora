import assert from 'node:assert/strict';
import { initial, change, visible } from './segment-proof-state.mjs';

const example = {
  "steps": [
    [
      "word",
      "fo"
    ],
    [
      "word",
      "go"
    ],
    [
      "space",
      "wide"
    ],
    [
      "back",
      ""
    ],
    [
      "word",
      "up"
    ]
  ],
  "field": "proof",
  "value": "fo..up"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('segment-proof: public example passed');
