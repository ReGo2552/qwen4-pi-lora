import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './mat-crop.mjs';
const fixtures = [[{"width":9,"height":8,"rw":4,"rh":3},[0,1,8,6]],[{"width":2,"height":1,"rw":4,"rh":3},[1,0,0,0]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("paper.inset",sample("paper.inset")), [7,2]);
assert.deepEqual(apply("plot.extent",sample("plot.extent")), [-1,4,5,8]);
assert.deepEqual(apply("press.tint",sample("press.tint")), [{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}]);
console.log('Public command checks passed');
