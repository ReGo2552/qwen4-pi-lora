import assert from 'node:assert/strict';
import { decode } from './score-brackets-inputs.mjs';
import { calculate } from './score-brackets-engine.mjs';

const examples = [
  {
    "a": "show hide show show",
    "b": "1:3:brace 2:3:line 3:4:bracket",
    "want": "brace@1-2 bracket@2-3"
  },
  {
    "a": "hide show hide",
    "b": "1:3:brace",
    "want": "-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'score-brackets: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('score-brackets: public example passed');
