import assert from 'node:assert/strict';
import { decode } from './shuttle-court-inputs.mjs';
import { calculate } from './shuttle-court-engine.mjs';

const examples = [
  {
    "a": "1 4",
    "b": "A B A",
    "want": "A:R B:L A:L"
  },
  {
    "a": "0 0",
    "b": "X B B",
    "want": "B:L B:R"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'shuttle-court: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('shuttle-court: public example passed');
