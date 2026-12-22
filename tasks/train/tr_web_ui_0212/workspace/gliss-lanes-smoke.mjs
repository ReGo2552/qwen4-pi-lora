import assert from 'node:assert/strict';
import { decode } from './gliss-lanes-inputs.mjs';
import { calculate } from './gliss-lanes-engine.mjs';

const examples = [
  {
    "a": "0:4:a 4:6:b 3:1:c 1:5:d",
    "b": "1 11",
    "want": "a:1 b:1 c:11 d:2"
  },
  {
    "a": "5:2:a 2:2:z 1:4:b 3:6:c",
    "b": "3 8",
    "want": "a:8 b:3 c:4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'gliss-lanes: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('gliss-lanes: public example passed');
