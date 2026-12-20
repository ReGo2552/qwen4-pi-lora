import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './pegwheel.mjs';
const fixtures = [[{"digits":[0,0,0],"bases":[2,6,10],"delta":-1},[1,5,9]],[{"digits":[1,3],"bases":[3,4],"delta":1},[2,0]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("table.chips",sample("table.chips")), {"used":[2,1,1],"remainder":1});
assert.deepEqual(apply("board.rays",sample("board.rays")), [1,3,4]);
assert.deepEqual(apply("score.gaps",sample("score.gaps")), [4,3,-1,3]);
console.log('Public command checks passed');
