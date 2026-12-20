import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './riser-template.mjs';
const fixtures = [[{"start":[0,5],"n":3,"rise":-2},[[0,5],[1,4],[2,3],[3,3]]],[{"start":[2,2],"n":1,"rise":0},[[2,2],[3,2]]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("tile.band",sample("tile.band")), 1);
assert.deepEqual(apply("press.ink",sample("press.ink")), [["teal",7],["red",4]]);
assert.deepEqual(apply("paper.mm",sample("paper.mm")), [1000,500]);
console.log('Public command checks passed');
