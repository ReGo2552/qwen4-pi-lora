import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './peg-judge.mjs';
const fixtures = [[{"solution":["R","B","B","B"],"guess":["G","R","R","R"]},{"placed":0,"near":1}],[{"solution":["R","R"],"guess":["R","R"]},{"placed":2,"near":0}]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("table.hands",sample("table.hands")), [["a","d"],["b"],["c"]]);
assert.deepEqual(apply("table.chips",sample("table.chips")), {"used":[2,1,1],"remainder":1});
assert.deepEqual(apply("board.rays",sample("board.rays")), [1,3,4]);
console.log('Public command checks passed');
