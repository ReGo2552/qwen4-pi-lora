import assert from 'node:assert/strict';
import { decode } from './keypad-words-inputs.mjs';
import { calculate } from './keypad-words-engine.mjs';

const examples = [
  {
    "a": "Good:5 HOME:7 gone:4",
    "b": "4663",
    "want": "HOME,Good,gone"
  },
  {
    "a": "abc:1 CAB:1 doc:3",
    "b": "?22",
    "want": "abc,CAB"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'keypad-words: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('keypad-words: public example passed');
