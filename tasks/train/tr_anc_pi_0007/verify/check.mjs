import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/chord-lift.mjs'));
const fixtures=[[{"notes":[71,65,68],"inversions":6},[89,92,95]],[{"notes":[80,77,76,85,78],"inversions":11},[101,102,104,109,112]],[{"notes":[56],"inversions":10},[176]],[{"notes":[58,68],"inversions":9},[116,118]],[{"notes":[68,65,74],"inversions":8},[98,101,104]],[{"notes":[81,79,78,74],"inversions":7},[93,98,102,103]],[{"notes":[54,55,49,56,59],"inversions":6},[66,67,68,71,73]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"chord-lift","input":{"notes":[64,60,67],"inversions":2}}];
assert.deepEqual(cli(["--batch"],batch),[[[0,false],[1,true],[3,false]],[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[48,50],[3,3,4],[1,4,7],[67,72,76]]);
assert.deepEqual(help('chord-lift').fields,["notes","inversions"]);
