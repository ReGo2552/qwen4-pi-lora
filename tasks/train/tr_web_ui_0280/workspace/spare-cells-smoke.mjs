import assert from 'node:assert/strict';
import { decode } from './spare-cells-inputs.mjs';
import { calculate } from './spare-cells-engine.mjs';

const examples = [
  {
    "a": "1 2",
    "b": "empty 2 4 5 8",
    "want": "yes yes no no"
  },
  {
    "a": "2 0",
    "b": "used -2 0 3 4",
    "want": "no no yes no"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'spare-cells: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('spare-cells: public example passed');
