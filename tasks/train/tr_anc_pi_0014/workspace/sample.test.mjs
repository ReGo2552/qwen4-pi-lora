import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './chalk-walk.mjs';
const fixtures = [[{"moves":[["R",3],["U",1],["L",2],["D",3]]},[1,0]],[{"moves":[["U",0],["L",4]]},null]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("board.rays",sample("board.rays")), [1,3,4]);
assert.deepEqual(apply("score.gaps",sample("score.gaps")), [4,3,-1,3]);
assert.deepEqual(apply("turn.clock",sample("turn.clock")), "C");
console.log('Public command checks passed');
