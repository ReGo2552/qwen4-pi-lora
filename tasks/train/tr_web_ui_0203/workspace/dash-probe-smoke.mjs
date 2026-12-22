import assert from 'node:assert/strict';
import { decode } from './dash-probe-inputs.mjs';
import { calculate } from './dash-probe-engine.mjs';

const examples = [
  {
    "a": "3 2",
    "b": "0 2 3 4 5 -1",
    "want": "##..#."
  },
  {
    "a": "2 1 3",
    "b": "0 6 8 9 12",
    "want": "#.#.#"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'dash-probe: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('dash-probe: public example passed');
