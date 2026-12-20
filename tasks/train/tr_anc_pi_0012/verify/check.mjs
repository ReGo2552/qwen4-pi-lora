import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/pair-spacing.mjs'));
const fixtures=[[{"text":"🙂A🙂","pairs":{"🙂A":1,"A🙂":-2},"widths":{"A":0},"fallback":5},[0,6,4]],[{"text":"ViiAiVA\ni\n🙂","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,7,7,10,18,18,26,null,0,null,0]],[{"text":"🙂AAiA\n🙂\n🙂🙂A🙂🙂","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,5,13,21,24,null,0,null,0,5,10,18,23]],[{"text":"A\n","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,null]],[{"text":"AV\n\n","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,6,null,null]],[{"text":"iViVVV","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,0,7,7,14,21]],[{"text":"iVViA\nVA","pairs":{"AV":-2,"VA":1,"iA":3},"widths":{"A":8,"V":7,"i":0},"fallback":5},[0,0,7,14,17,null,0,8]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"pair-spacing","input":{"text":"AV","pairs":{"AV":-2},"widths":{"A":5,"V":5},"fallback":6}}];
assert.deepEqual(cli(["--batch"],batch),[[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],1,[14,9],[0,3]]);
assert.deepEqual(help('pair-spacing').fields,["text","pairs","widths","fallback"]);
