import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './tab-measure.mjs';
const fixtures = [[{"text":"\tA","start":4,"width":4},9],[{"text":"🪁\t","start":0,"width":3},3]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("plot.snap",sample("plot.snap")), [14,9]);
assert.deepEqual(apply("paper.stacks",sample("paper.stacks")), [{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}]);
assert.deepEqual(apply("paper.inset",sample("paper.inset")), [7,2]);
console.log('Public command checks passed');
