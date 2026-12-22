import assert from 'node:assert/strict';
import { decode } from './spot-knockout-inputs.mjs';
import { calculate } from './spot-knockout-engine.mjs';

const examples = [
  {
    "a": "ZBA",
    "b": "O:A O:Z K:B W:-",
    "want": "A/ZA/B/-"
  },
  {
    "a": "ABC",
    "b": "O:X O:AC K:-",
    "want": "-/AC/-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'spot-knockout: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('spot-knockout: public example passed');
