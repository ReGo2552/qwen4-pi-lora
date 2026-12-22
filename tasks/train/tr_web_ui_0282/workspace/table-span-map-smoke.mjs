import assert from 'node:assert/strict';
import { decode } from './table-span-map-inputs.mjs';
import { calculate } from './table-span-map-engine.mjs';

const examples = [
  {
    "a": "A:0:1 B:1:2 / C:1:2 / D:1:1",
    "b": "0:2 1:0 1:2 2:0 2:1",
    "want": "B A C A D"
  },
  {
    "a": "X:2:2 / Y:1:1",
    "b": "1:1 1:2 2:0",
    "want": "X Y -"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'table-span-map: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('table-span-map: public example passed');
