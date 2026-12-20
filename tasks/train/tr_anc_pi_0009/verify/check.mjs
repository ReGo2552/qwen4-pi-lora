import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/mat-crop.mjs'));
const fixtures=[[{"width":17,"height":13,"rw":3,"rh":2},[1,1,15,10]],[{"width":187,"height":69,"rw":7,"rh":7},[62,3,63,63]],[{"width":35,"height":84,"rw":6,"rh":4},[2,32,30,20]],[{"width":76,"height":99,"rw":5,"rh":1},[0,42,75,15]],[{"width":117,"height":114,"rw":4,"rh":9},[34,3,48,108]],[{"width":158,"height":129,"rw":3,"rh":6},[47,1,63,126]],[{"width":6,"height":144,"rw":2,"rh":3},[0,67,6,9]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"mat-crop","input":{"width":9,"height":8,"rw":4,"rh":3}}];
assert.deepEqual(cli(["--batch"],batch),[[7,2],1,[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[0,1,8,6]]);
assert.deepEqual(help('mat-crop').fields,["width","height","rw","rh"]);
