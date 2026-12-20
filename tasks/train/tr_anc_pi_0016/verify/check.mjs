import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/pedal-monitor.mjs'));
const fixtures=[[{"events":[]},[]],[{"events":[["pedal",false],["up",64]]},[[],[]]],[{"events":[["down",64],["pedal",true],["pedal",false],["pedal",false]]},[[64],[64],[64],[64]]],[{"events":[["down",63],["pedal",false],["pedal",true],["down",61],["down",61],["up",61]]},[[63],[63],[63],[61,63],[61,63],[61,63]]],[{"events":[["up",60],["up",63],["up",60],["down",63],["down",60],["up",63],["pedal",false],["pedal",false]]},[[],[],[],[63],[60,63],[60],[60],[60]]],[{"events":[["pedal",true],["up",60],["pedal",false],["down",65],["down",63],["up",60],["pedal",false],["pedal",false],["pedal",true],["pedal",false]]},[[],[],[],[65],[63,65],[63,65],[63,65],[63,65],[63,65],[63,65]]],[{"events":[["pedal",true],["pedal",true],["down",65],["up",65],["up",60],["down",65],["down",61],["pedal",true],["up",65],["pedal",true],["down",62],["pedal",true]]},[[],[],[65],[65],[65],[65],[61,65],[61,65],[61,65],[61,65],[61,62,65],[61,62,65]]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"audio.pan","input":{"sample":20,"left":0,"right":80}},{"name":"track.flatten","input":{"sections":[[1,2],[],[4]]}},{"name":"track.peak","input":{"samples":[-4,4,2]}},{"name":"lane.thin","input":{"changes":[[0,2],[4,2],[6,0],[8,2]]}},{"name":"note.transpose","input":{"keys":[46,48,54],"shift":2,"low":48,"high":55}},{"name":"audio.mix","input":{"tracks":[[2,1],[1],[0,2,4]]}},{"name":"track.backward","input":{"length":9,"cues":[1,4,7]}},{"name":"lane.threshold","input":{"values":[2,4,5,0],"limit":4}},{"name":"pedal-monitor","input":{"events":[["down",60],["pedal",true],["down",64],["up",60],["pedal",false]]}}];
assert.deepEqual(cli(["--batch"],batch),[[0,16],{"samples":[1,2,4],"starts":[0,2,2]},0,[[0,2],[6,0],[8,2]],[48,50],[3,3,4],[1,4,7],[[0,false],[1,true],[3,false]],[[60],[60],[60,64],[60,64],[64]]]);
assert.deepEqual(help('pedal-monitor').fields,["events"]);
