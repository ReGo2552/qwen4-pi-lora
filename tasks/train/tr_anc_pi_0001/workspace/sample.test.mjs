import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './needle-account.mjs';
const fixtures = [[{"available":0,"row":["YO","K"]},{"used":0,"made":1,"stop":1}],[{"available":1,"row":["K2"]},{"used":0,"made":0,"stop":0}]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("paper.inset",sample("paper.inset")), [7,2]);
assert.deepEqual(apply("plot.extent",sample("plot.extent")), [-1,4,5,8]);
assert.deepEqual(apply("press.tint",sample("press.tint")), [{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}]);
console.log('Public command checks passed');
