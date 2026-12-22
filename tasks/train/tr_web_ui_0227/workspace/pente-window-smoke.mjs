import assert from 'node:assert/strict';
import { decode } from './pente-window-inputs.mjs';
import { calculate } from './pente-window-engine.mjs';

const examples = [
  {
    "a": "XX.XXO.X",
    "b": "4 X",
    "want": "2"
  },
  {
    "a": "X..OXX.",
    "b": "3 X",
    "want": "6"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pente-window: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pente-window: public example passed');
