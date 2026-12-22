import assert from 'node:assert/strict';
import { decode } from './disclosure-banks-inputs.mjs';
import { calculate } from './disclosure-banks-engine.mjs';

const examples = [
  {
    "a": "intro:x route:x notes:- tools:-",
    "b": "open:intro open:notes open:tools open:route",
    "want": "route notes tools"
  },
  {
    "a": "a:g b:g c:h",
    "b": "open:no open:c open:a toggle:b close:c",
    "want": "b"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'disclosure-banks: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('disclosure-banks: public example passed');
