import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './pedal-monitor.mjs';
const fixtures = [[{"events":[["down",60],["pedal",true],["down",64],["up",60],["pedal",false]]},[[60],[60],[60,64],[60,64],[64]]],[{"events":[["pedal",true],["up",70]]},[[],[]]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("audio.pan",sample("audio.pan")), [0,16]);
assert.deepEqual(apply("lane.thin",sample("lane.thin")), [[0,2],[6,0],[8,2]]);
assert.deepEqual(apply("track.backward",sample("track.backward")), [1,4,7]);
console.log('Public command checks passed');
