import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './swing-grid.mjs';
const fixtures = [[{"tick":-4,"unit":4,"delay":6},-2],[{"tick":8,"unit":4,"delay":5},8]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("track.backward",sample("track.backward")), [1,4,7]);
assert.deepEqual(apply("track.flatten",sample("track.flatten")), {"samples":[1,2,4],"starts":[0,2,2]});
assert.deepEqual(apply("note.transpose",sample("note.transpose")), [48,50]);
console.log('Public command checks passed');
