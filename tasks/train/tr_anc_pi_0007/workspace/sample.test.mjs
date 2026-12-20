import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './chord-lift.mjs';
const fixtures = [[{"notes":[64,60,67],"inversions":2},[67,72,76]],[{"notes":[48],"inversions":4},[96]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("lane.threshold",sample("lane.threshold")), [[0,false],[1,true],[3,false]]);
assert.deepEqual(apply("track.peak",sample("track.peak")), 0);
assert.deepEqual(apply("audio.mix",sample("audio.mix")), [3,3,4]);
console.log('Public command checks passed');
