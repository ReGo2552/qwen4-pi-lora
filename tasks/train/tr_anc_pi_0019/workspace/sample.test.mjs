import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './pass-the-token.mjs';
const fixtures = [[{"queue":["A","B","C"],"offset":-1,"skip":1},["C","A","B"]],[{"queue":[],"offset":0,"skip":4},[]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("table.chips",sample("table.chips")), {"used":[2,1,1],"remainder":1});
assert.deepEqual(apply("board.rays",sample("board.rays")), [1,3,4]);
assert.deepEqual(apply("score.gaps",sample("score.gaps")), [4,3,-1,3]);
console.log('Public command checks passed');
