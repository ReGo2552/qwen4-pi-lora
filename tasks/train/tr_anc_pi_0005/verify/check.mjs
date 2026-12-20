import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/dice-tray.mjs'));
const fixtures=[[{"values":[2,2],"drop":2},0],[{"values":[1,6,6,1,1,4,1],"drop":3},17],[{"values":[4,6,4,4,6,2,4],"drop":6},6],[{"values":[2,4,6,2,4,3,4],"drop":0},25],[{"values":[5,5,5,4,5,5,1],"drop":7},0],[{"values":[5,1,3,4,3,3,4],"drop":4},13],[{"values":[6,5,6,4,1,6,6],"drop":2},29]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"dice-tray","input":{"values":[1,1,1,6],"drop":1}}];
assert.deepEqual(cli(["--batch"],batch),[["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",8]);
assert.deepEqual(help('dice-tray').fields,["values","drop"]);
