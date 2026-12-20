import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './cut-outline.mjs';
const fixtures = [[{"cells":[[1],[1]]},6],[{"cells":[[1,1,1],[1,0,1],[1,1,1]]},16]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("press.ink",sample("press.ink")), [["teal",7],["red",4]]);
assert.deepEqual(apply("paper.mm",sample("paper.mm")), [1000,500]);
assert.deepEqual(apply("plot.snap",sample("plot.snap")), [14,9]);
console.log('Public command checks passed');
