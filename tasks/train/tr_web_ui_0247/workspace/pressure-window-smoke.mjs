import assert from 'node:assert/strict';
import { decode } from './pressure-window-inputs.mjs';
import { calculate } from './pressure-window-engine.mjs';

const examples = [
  {
    "a": "010 999 /",
    "b": "951",
    "want": "901.0 999.9 ?"
  },
  {
    "a": "132 020",
    "b": "1014",
    "want": "1013.2 1002.0"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pressure-window: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pressure-window: public example passed');
