import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './lamp-fade.mjs';
const fixtures = [[{"left":[1],"right":[1],"index":1,"steps":2},[1]],[{"left":[0,255],"right":[255,0],"index":1,"steps":3},[85,170]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("note.transpose",sample("note.transpose")), [48,50]);
assert.deepEqual(apply("lane.threshold",sample("lane.threshold")), [[0,false],[1,true],[3,false]]);
assert.deepEqual(apply("track.peak",sample("track.peak")), 0);
console.log('Public command checks passed');
