import assert from 'node:assert/strict';
import { initial, change, visible } from './tile-borders-state.mjs';

const example = {
  "steps": [
    [
      "trace",
      "N"
    ],
    [
      "trace",
      "W"
    ],
    [
      "spin",
      ""
    ]
  ],
  "field": "edges",
  "value": "NE"
};
let draft = initial();
for (const [control, value] of example.steps) {
  const retained = JSON.stringify(draft);
  const updated = change(draft, control, value);
  assert.equal(JSON.stringify(draft), retained, 'previous reading was mutated');
  draft = updated;
}
assert.equal(String(visible(draft)[example.field]), example.value, example.field);
console.log('tile-borders: public example passed');
