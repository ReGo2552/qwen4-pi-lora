import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './pair-spacing.mjs';
const fixtures = [[{"text":"AV","pairs":{"AV":-2},"widths":{"A":5,"V":5},"fallback":6},[0,3]],[{"text":"A\nV","pairs":{"AV":-2},"widths":{"A":4},"fallback":7},[0,null,0]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("plot.extent",sample("plot.extent")), [-1,4,5,8]);
assert.deepEqual(apply("press.tint",sample("press.tint")), [{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}]);
assert.deepEqual(apply("tile.band",sample("tile.band")), 1);
console.log('Public command checks passed');
