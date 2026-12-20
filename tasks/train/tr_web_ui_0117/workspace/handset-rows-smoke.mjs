import assert from 'node:assert/strict';
import { initial, change, visible } from './handset-rows-state.mjs';

const example = {
  "steps": [
    [
      "pick",
      "a"
    ],
    [
      "lock",
      ""
    ],
    [
      "pick",
      "b"
    ],
    [
      "mend",
      ""
    ],
    [
      "mend",
      ""
    ]
  ],
  "field": "line",
  "value": "a"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('handset-rows: public example passed');
