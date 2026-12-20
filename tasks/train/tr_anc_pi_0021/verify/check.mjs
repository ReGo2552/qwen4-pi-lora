import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/cut-outline.mjs'));
const fixtures=[[{"cells":[]},0],[{"cells":[[1,1]]},6],[{"cells":[[0],[0],[1]]},4],[{"cells":[[0,1,0,1,1,1],[0,1,1,0,1,0],[1,0,1,1,1,0],[0,1,1,1,0,0]]},30],[{"cells":[[1,0,1,0,0],[0,0,1,1,0],[0,0,0,0,1],[0,0,0,0,1],[1,0,0,1,0],[0,1,0,1,1]]},34],[{"cells":[[1,0,0,0],[0,0,0,0]]},4],[{"cells":[[1,1,1],[0,0,1],[1,1,0]]},16]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"cut-outline","input":{"cells":[[1],[1]]}}];
assert.deepEqual(cli(["--batch"],batch),[[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],1,[14,9],[-1,4,5,8],6]);
assert.deepEqual(help('cut-outline').fields,["cells"]);
