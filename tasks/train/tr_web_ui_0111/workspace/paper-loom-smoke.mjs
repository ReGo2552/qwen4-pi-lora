import assert from 'node:assert/strict';
import { initial, change, visible } from './paper-loom-state.mjs';

const example = {
  "steps": [
    [
      "cut",
      "2"
    ],
    [
      "mount",
      "w"
    ],
    [
      "return",
      ""
    ]
  ],
  "field": "rest",
  "value": "2/3/5"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('paper-loom: public example passed');
