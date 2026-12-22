import assert from 'node:assert/strict';
import { decode } from './pitch-brackets-inputs.mjs';
import { calculate } from './pitch-brackets-engine.mjs';

const examples = [
  {
    "a": "A:a B:b",
    "b": "open no-open reset close open",
    "want": "AA"
  },
  {
    "a": "L:l M:m",
    "b": "close no-open open close close",
    "want": "Mml"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'pitch-brackets: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('pitch-brackets: public example passed');
