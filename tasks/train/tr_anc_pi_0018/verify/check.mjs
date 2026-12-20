import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/riser-template.mjs'));
const fixtures=[[{"start":[-2,-4],"n":4,"rise":3},[[-2,-4],[-1,-4],[0,-3],[1,-2],[2,-1]]],[{"start":[-9,-3],"n":9,"rise":-11},[[-9,-3],[-8,-5],[-7,-6],[-6,-7],[-5,-8],[-4,-10],[-3,-11],[-2,-12],[-1,-13],[0,-14]]],[{"start":[-10,4],"n":8,"rise":1},[[-10,4],[-9,4],[-8,4],[-7,4],[-6,4],[-5,4],[-4,4],[-3,4],[-2,5]]],[{"start":[10,-6],"n":7,"rise":13},[[10,-6],[11,-5],[12,-3],[13,-1],[14,1],[15,3],[16,5],[17,7]]],[{"start":[9,1],"n":6,"rise":-4},[[9,1],[10,0],[11,-1],[12,-1],[13,-2],[14,-3],[15,-3]]],[{"start":[8,8],"n":5,"rise":8},[[8,8],[9,9],[10,11],[11,12],[12,14],[13,16]]],[{"start":[7,-2],"n":4,"rise":-9},[[7,-2],[8,-5],[9,-7],[10,-9],[11,-11]]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"riser-template","input":{"start":[0,5],"n":3,"rise":-2}}];
assert.deepEqual(cli(["--batch"],batch),[1,[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],[[0,5],[1,4],[2,3],[3,3]]]);
assert.deepEqual(help('riser-template').fields,["start","n","rise"]);
