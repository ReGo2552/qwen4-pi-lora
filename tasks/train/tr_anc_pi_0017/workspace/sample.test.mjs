import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './lanesheet.mjs';
const fixtures = [[{"rolls":[10,10,10,10,10,10,10,10,10,10,10,10]},[30,60,90,120,150,180,210,240,270,300]],[{"rolls":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]},[0,0,0,0,0,0,0,0,0,0]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("score.gaps",sample("score.gaps")), [4,3,-1,3]);
assert.deepEqual(apply("turn.clock",sample("turn.clock")), "C");
assert.deepEqual(apply("score.tie",sample("score.tie")), ["m","q"]);
console.log('Public command checks passed');
