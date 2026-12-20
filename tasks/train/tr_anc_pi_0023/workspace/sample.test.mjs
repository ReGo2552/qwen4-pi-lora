import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './loop-gates.mjs';
const fixtures = [[{"pulses":[1,0,1]},[2]],[{"pulses":[0,1,0]},[1]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("lane.threshold",sample("lane.threshold")), [[0,false],[1,true],[3,false]]);
assert.deepEqual(apply("track.peak",sample("track.peak")), 0);
assert.deepEqual(apply("audio.mix",sample("audio.mix")), [3,3,4]);
console.log('Public command checks passed');
