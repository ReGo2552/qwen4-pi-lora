import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/lamp-fade.mjs'));
const fixtures=[[{"left":[],"right":[],"index":0,"steps":1},[]],[{"left":[215,25,159],"right":[166,155,160],"steps":7,"index":6},[173,136,160]],[{"left":[253,211,180,117],"right":[148,155,141,54],"steps":4,"index":3},[174,169,151,70]],[{"left":[228,134,210,112,97],"right":[183,144,240,247,253],"steps":1,"index":0},[228,134,210,112,97]],[{"left":[77],"right":[166],"steps":9,"index":5},[126]],[{"left":[104,145],"right":[209,150],"steps":6,"index":6},[209,150]],[{"left":[161,247,182],"right":[141,69,163],"steps":3,"index":3},[141,69,163]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"lamp-fade","input":{"left":[1],"right":[1],"index":1,"steps":2}}];
assert.deepEqual(cli(["--batch"],batch),[[48,50],[3,3,4],[1,4,7],[[0,false],[1,true],[3,false]],[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[1]]);
assert.deepEqual(help('lamp-fade').fields,["left","right","index","steps"]);
