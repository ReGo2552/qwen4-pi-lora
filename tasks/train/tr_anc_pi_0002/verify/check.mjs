import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/blade-layout.mjs'));
const fixtures=[[{"x":2,"y":3,"width":4,"height":6,"turns":4},[2,3,4,6]],[{"x":4,"y":0,"width":17,"height":12,"turns":-4},[4,0,17,12]],[{"x":0,"y":5,"width":6,"height":11,"turns":-5},[5,5,11,6]],[{"x":1,"y":4,"width":8,"height":10,"turns":-6},[6,5,8,10]],[{"x":2,"y":3,"width":10,"height":9,"turns":-7},[5,2,9,10]],[{"x":3,"y":2,"width":12,"height":8,"turns":-8},[3,2,12,8]],[{"x":4,"y":1,"width":14,"height":7,"turns":-9},[1,9,7,14]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"blade-layout","input":{"x":1,"y":4,"width":3,"height":5,"turns":1}}];
assert.deepEqual(cli(["--batch"],batch),[1,[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],[0,1,5,3]]);
assert.deepEqual(help('blade-layout').fields,["x","y","width","height","turns"]);
