import assert from 'node:assert/strict';
import { initial, change, visible } from './transit-strip-state.mjs';

const example = {
  "steps": [
    [
      "stamp",
      "a"
    ],
    [
      "stamp",
      "b"
    ],
    [
      "stamp",
      "a"
    ],
    [
      "stamp",
      "b"
    ],
    [
      "clip",
      ""
    ]
  ],
  "field": "strip",
  "value": "b>a>b"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('transit-strip: public example passed');
