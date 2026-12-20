import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {fixture} from './fixture.mjs';
import {report} from './review-trailers.mjs';
const {root,git,write,commit,close}=fixture();
const ask=(x)=>report(root,x);
try {
const ref=commit('note','body\n\nReviewed-by: A <A@fixture.invalid>');
assert.deepEqual(ask({ref}),['a@fixture.invalid']);

const sample={ref};
const pair=[sample,sample];
const batch=spawnSync(process.execPath,['inspect.mjs','--pretty','--batch','--',root],{
  input:JSON.stringify(pair),
  encoding:'utf8',
  timeout:30000,
});
assert.ifError(batch.error);
assert.equal(batch.status,0,batch.stderr);
assert.deepEqual(JSON.parse(batch.stdout),pair.map(ask));
const rejected=spawnSync(process.execPath,['inspect.mjs','--batch',root],{
  input:'{}',
  encoding:'utf8',
  timeout:30000,
});
assert.ifError(rejected.error);
assert.equal(rejected.status,2);
assert.match(rejected.stderr,/JSON array/);
} finally { close(); }
console.log("Synthetic fixture passed");
