import assert from 'node:assert/strict';
import { decode } from './container-axis-inputs.mjs';
import { calculate } from './container-axis-engine.mjs';

const examples = [
  {
    "a": "pane:size:90:60 pane:inline:40:20",
    "b": "pane:w pane:h *:h",
    "want": "40 60 60"
  },
  {
    "a": "a:none:2:5 b:inline:4:7",
    "b": "a:w b:h b:w",
    "want": "- - 4"
  }
];
for (const sample of examples) {
  const view=String(calculate(decode(sample.a,sample.b)));
  assert.equal(view, sample.want, 'container-axis: ' + JSON.stringify([sample.a,sample.b]));
}
console.log('container-axis: public example passed');
