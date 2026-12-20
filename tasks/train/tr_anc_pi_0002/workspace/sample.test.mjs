import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './blade-layout.mjs';
const fixtures = [[{"x":1,"y":4,"width":3,"height":5,"turns":1},[0,1,5,3]],[{"x":0,"y":0,"width":2,"height":7,"turns":-1},[0,1,7,2]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("tile.band",sample("tile.band")), 1);
assert.deepEqual(apply("press.ink",sample("press.ink")), [["teal",7],["red",4]]);
assert.deepEqual(apply("paper.mm",sample("paper.mm")), [1000,500]);
console.log('Public command checks passed');
