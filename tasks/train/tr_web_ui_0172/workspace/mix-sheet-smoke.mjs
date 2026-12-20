import assert from 'node:assert/strict';
import { initial, change, visible } from './api.mjs';

const example = {
  "steps": [
    [
      "record",
      "a"
    ],
    [
      "record",
      "b"
    ],
    [
      "record",
      "c"
    ],
    [
      "listen",
      "b"
    ],
    [
      "discard",
      ""
    ]
  ],
  "field": "cue",
  "value": "c"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('mix-sheet: public example passed');
