import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/needle-account.mjs'));
const fixtures=[[{"available":3,"row":["P","K2","YO","BO"]},{"used":3,"made":3,"stop":3}],[{"available":0,"row":[]},{"used":0,"made":0,"stop":null}],[{"available":3,"row":["K2","YO","K2","K","K","K","K2","K2","P","P","SL"]},{"used":2,"made":2,"stop":2}],[{"available":4,"row":[]},{"used":0,"made":0,"stop":null}],[{"available":5,"row":["BO","YO"]},{"used":1,"made":1,"stop":null}],[{"available":6,"row":["SL","SL","BO","YO"]},{"used":3,"made":3,"stop":null}],[{"available":7,"row":["M1","YO","M1","K2","P","P"]},{"used":4,"made":6,"stop":null}],[{"available":0,"row":["P","K","SL","YO","K2","YO","P","M1"]},{"used":0,"made":0,"stop":0}]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"needle-account","input":{"available":0,"row":["YO","K"]}}];
assert.deepEqual(cli(["--batch"],batch),[[7,2],1,[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],{"used":0,"made":1,"stop":1}]);
assert.deepEqual(help('needle-account').fields,["available","row"]);
