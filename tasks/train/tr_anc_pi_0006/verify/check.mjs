import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/swing-grid.mjs'));
const fixtures=[[{"tick":-12,"unit":4,"delay":5},-11],[{"tick":36,"unit":6,"delay":10},36],[{"tick":-120,"unit":3,"delay":3},-120],[{"tick":11,"unit":11,"delay":19},19],[{"tick":336,"unit":8,"delay":11},336],[{"tick":-20,"unit":5,"delay":7},-20],[{"tick":481,"unit":13,"delay":13},481]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"swing-grid","input":{"tick":-4,"unit":4,"delay":6}}];
assert.deepEqual(cli(["--batch"],batch),[[1,4,7],[[0,false],[1,true],[3,false]],[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[48,50],[3,3,4],-2]);
assert.deepEqual(help('swing-grid').fields,["tick","unit","delay"]);
