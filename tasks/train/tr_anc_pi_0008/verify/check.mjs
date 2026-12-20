import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/additive-meter.mjs'));
const fixtures=[[{"groups":[1,1,4],"origin":8},[2,3,4]],[{"groups":[5],"origin":-18},[2]],[{"groups":[4,7,5,2,6,5],"origin":23},[23,27,5,10,12,18]],[{"groups":[4,3,4,5,2],"origin":-49},[5,9,12,16,3]],[{"groups":[3,7,5,7],"origin":-8},[14,17,2,7]],[{"groups":[7,4,2],"origin":33},[7,1,5]],[{"groups":[3,4],"origin":-39},[3,6]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"additive-meter","input":{"groups":[3,2,2],"origin":-2}}];
assert.deepEqual(cli(["--batch"],batch),[[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[48,50],[3,3,4],[1,4,7],[[0,false],[1,true],[3,false]],[5,1,3]]);
assert.deepEqual(help('additive-meter').fields,["groups","origin"]);
