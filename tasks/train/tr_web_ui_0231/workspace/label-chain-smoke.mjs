import assert from 'node:assert/strict';
import { decode } from './label-chain-inputs.mjs';
import { calculate } from './label-chain-engine.mjs';

const examples = [
  {
    "a": "A=@B,C B=North_hall C=@B,B",
    "b": "A C",
    "want": "North hall North hall North hall/North hall North hall"
  },
  {
    "a": "x=@y,z y=@x z=Bell",
    "b": "x y T",
    "want": "Bell/Bell/-"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'label-chain: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('label-chain: public example passed');
