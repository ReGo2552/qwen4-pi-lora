import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './letterpress-rack.mjs';
const fixtures = [[{"words":["A?","AA"],"points":{"A":3,"?":9},"bonus":{"A?":2}},[6,6]],[{"words":[],"points":{},"bonus":{}},[]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("board.rays",sample("board.rays")), [1,3,4]);
assert.deepEqual(apply("score.gaps",sample("score.gaps")), [4,3,-1,3]);
assert.deepEqual(apply("turn.clock",sample("turn.clock")), "C");
console.log('Public command checks passed');
