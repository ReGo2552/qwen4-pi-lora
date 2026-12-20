import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './additive-meter.mjs';
const fixtures = [[{"groups":[3,2,2],"origin":-2},[5,1,3]],[{"groups":[5],"origin":5},[0]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("audio.pan",sample("audio.pan")), [0,16]);
assert.deepEqual(apply("lane.thin",sample("lane.thin")), [[0,2],[6,0],[8,2]]);
assert.deepEqual(apply("track.backward",sample("track.backward")), [1,4,7]);
console.log('Public command checks passed');
