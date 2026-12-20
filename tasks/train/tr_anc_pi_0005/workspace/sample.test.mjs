import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './dice-tray.mjs';
const fixtures = [[{"values":[1,1,1,6],"drop":1},8],[{"values":[],"drop":0},0]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("table.reserve",sample("table.reserve")), ["b","a"]);
assert.deepEqual(apply("table.hands",sample("table.hands")), [["a","d"],["b"],["c"]]);
assert.deepEqual(apply("table.chips",sample("table.chips")), {"used":[2,1,1],"remainder":1});
console.log('Public command checks passed');
