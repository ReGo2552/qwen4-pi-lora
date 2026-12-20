import assert from 'node:assert/strict';
import { initial, change, visible } from './shell-rack-state.mjs';

const example = {
  "steps": [
    [
      "stamp",
      "a"
    ],
    [
      "mode",
      "rub"
    ],
    [
      "stamp",
      "a"
    ],
    [
      "mode",
      "ink"
    ],
    [
      "reprint",
      "a"
    ]
  ],
  "field": "counts",
  "value": "1/2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('shell-rack: public example passed');
