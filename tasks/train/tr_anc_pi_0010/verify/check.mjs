import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/lens-barrel.mjs'));
const fixtures=[[{"wideMM":18,"longMM":55,"wideTenths":35,"longTenths":56,"stabilized":true},"18–55mm f/3.5–5.6 IS"],[{"wideMM":70,"longMM":200,"wideTenths":40,"longTenths":40,"stabilized":true},"70–200mm f/4 IS"],[{"wideMM":26,"longMM":26,"wideTenths":14,"longTenths":14,"stabilized":true},"26mm f/1.4 IS"],[{"wideMM":16,"longMM":48,"wideTenths":25,"longTenths":31,"stabilized":false},"16–48mm f/2.5–3.1"],[{"wideMM":57,"longMM":91,"wideTenths":36,"longTenths":36,"stabilized":false},"57–91mm f/3.6"],[{"wideMM":47,"longMM":83,"wideTenths":17,"longTenths":24,"stabilized":false},"47–83mm f/1.7–2.4"],[{"wideMM":37,"longMM":75,"wideTenths":28,"longTenths":31,"stabilized":true},"37–75mm f/2.8–3.1 IS"],[{"wideMM":27,"longMM":67,"wideTenths":39,"longTenths":39,"stabilized":false},"27–67mm f/3.9"]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"tile.band","input":{"widths":[2,5,1],"distance":2}},{"name":"plot.snap","input":{"point":[12,9],"origin":[2,1],"spacing":4}},{"name":"plot.extent","input":{"points":[[1,8],[-1,4],[5,7]]}},{"name":"press.ink","input":{"layers":[["red",2],["teal",7],["red",2]]}},{"name":"paper.stacks","input":{"stocks":["rag","rag","linen","rag"]}},{"name":"press.tint","input":{"before":[0,9,0,9],"after":[0,1,0,4]}},{"name":"paper.mm","input":{"size":[254,127],"dpi":100}},{"name":"paper.inset","input":{"size":[12,7],"margins":[2,1,3,4]}},{"name":"lens-barrel","input":{"wideMM":24,"longMM":70,"wideTenths":28,"longTenths":28,"stabilized":false}}];
assert.deepEqual(cli(["--batch"],batch),[1,[14,9],[-1,4,5,8],[["teal",7],["red",4]],[{"stock":"rag","count":2},{"stock":"linen","count":1},{"stock":"rag","count":1}],[{"index":1,"from":9,"to":1},{"index":3,"from":9,"to":4}],[1000,500],[7,2],"24–70mm f/2.8"]);
assert.deepEqual(help('lens-barrel').fields,["wideMM","longMM","wideTenths","longTenths","stabilized"]);
