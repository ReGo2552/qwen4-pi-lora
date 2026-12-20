import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './marquee-rows.mjs';
const fixtures = [[{"letters":"ABCD","rails":3},["A","BD","C"]],[{"letters":"🪁","rails":1},["🪁"]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("press.tint",sample("press.tint")), [{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}]);
assert.deepEqual(apply("tile.band",sample("tile.band")), 1);
assert.deepEqual(apply("press.ink",sample("press.ink")), [["teal",7],["red",4]]);
console.log('Public command checks passed');
