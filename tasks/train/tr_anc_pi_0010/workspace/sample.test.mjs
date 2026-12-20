import assert from 'node:assert/strict';
import {apply,help,sample,run,names} from './lens-barrel.mjs';
const fixtures = [[{"wideMM":24,"longMM":70,"wideTenths":28,"longTenths":28,"stabilized":false},"24–70mm f/2.8"],[{"wideMM":50,"longMM":50,"wideTenths":20,"longTenths":20,"stabilized":true},"50mm f/2 IS"]];
for (const [input,expected] of fixtures) assert.deepEqual(run(input),expected);
assert.deepEqual(apply("tile.band",sample("tile.band")), 1);
assert.deepEqual(apply("press.ink",sample("press.ink")), [["teal",7],["red",4]]);
assert.deepEqual(apply("paper.mm",sample("paper.mm")), [1000,500]);
console.log('Public command checks passed');
