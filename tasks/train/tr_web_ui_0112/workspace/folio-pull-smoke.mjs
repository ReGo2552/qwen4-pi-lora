import assert from 'node:assert/strict';
import { initial, change, visible } from './folio-pull-state.mjs';

const example = {
  "steps": [
    [
      "pull",
      "B"
    ],
    [
      "pull",
      "B"
    ],
    [
      "pin",
      "B2"
    ],
    [
      "sweep",
      ""
    ]
  ],
  "field": "mat",
  "value": "B2"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('folio-pull: public example passed');
