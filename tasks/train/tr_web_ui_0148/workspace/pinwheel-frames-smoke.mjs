import assert from 'node:assert/strict';
import { initial, change, visible } from './pinwheel-frames-state.mjs';

const example = {
  "steps": [
    [
      "frame",
      "a"
    ],
    [
      "repeat",
      "3"
    ],
    [
      "repeat",
      "3"
    ]
  ],
  "field": "left",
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
console.log('pinwheel-frames: public example passed');
