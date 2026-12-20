import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/tab-measure.mjs'));
const fixtures=[[{"text":"\t\t","start":0,"width":7},14],[{"text":"\tB☺A\t\tBB\t","start":22,"width":1},31],[{"text":"☺★🪁🪁\tA☺\t☺★☺","start":1,"width":6},15],[{"text":"\tBAAB\tB★B☺🪁A☺","start":11,"width":2},25],[{"text":"★A","start":21,"width":7},23],[{"text":"☺☺AB","start":0,"width":3},4],[{"text":"🪁🪁★☺🪁A","start":10,"width":8},16]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"tab-measure","input":{"text":"\tA","start":4,"width":4}}];
assert.deepEqual(cli(["--batch"],batch),[[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],1,9]);
assert.deepEqual(help('tab-measure').fields,["text","start","width"]);
