import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './snake-draw.mjs';
const fixtures = [[{"teams":["A","B","C"],"pick":4},"C"],[{"teams":["A","B"],"pick":5},"A"]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("turn.clock",sample("turn.clock")), "C");
assert.deepEqual(apply("score.tie",sample("score.tie")), ["m","q"]);
assert.deepEqual(apply("table.cut",sample("table.cut")), ["blue","lime","red"]);
console.log('Public command checks passed');
