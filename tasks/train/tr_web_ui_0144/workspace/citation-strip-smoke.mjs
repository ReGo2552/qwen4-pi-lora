import assert from 'node:assert/strict';
import { initial, change, visible } from './citation-strip-state.mjs';

const example = {
  "steps": [
    [
      "cite",
      "Ana/12"
    ],
    [
      "cite",
      "Ana/15"
    ]
  ],
  "field": "strip",
  "value": "Ana:12 / ibid:15"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('citation-strip: public example passed');
