import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './hex-compass.mjs';
const fixtures = [[{"cube":[1,-1,0],"turns":-1},[1,0,-1]],[{"cube":[2,2,-4],"turns":6},[2,2,-4]]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("table.reserve",sample("table.reserve")), ["b","a"]);
assert.deepEqual(apply("table.hands",sample("table.hands")), [["a","d"],["b"],["c"]]);
assert.deepEqual(apply("table.chips",sample("table.chips")), {"used":[2,1,1],"remainder":1});
console.log('Public command checks passed');
