import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/loop-gates.mjs'));
const fixtures=[[{"pulses":[]},[]],[{"pulses":[1]},[]],[{"pulses":[0,0,0,0,0,0]},[]],[{"pulses":[1,1,0,0,0,1,0]},[0,5]],[{"pulses":[1,0,1,1,0,1,0,0]},[0,2,5]],[{"pulses":[1,0,0,0,0,0,1,1,1]},[6]],[{"pulses":[1,1,1,0,1,0,0,0,1,1]},[4,8]],[{"pulses":[1,1,1,0,1,1,0,0,1,0,1]},[4,8,10]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"loop-gates","input":{"pulses":[1,0,1]}}];
assert.deepEqual(cli(["--batch"],batch),[[[0,false],[1,true],[3,false]],[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[48,50],[3,3,4],[1,4,7],[2]]);
assert.deepEqual(help('loop-gates').fields,["pulses"]);
