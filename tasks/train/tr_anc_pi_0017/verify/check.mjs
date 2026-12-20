import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/lanesheet.mjs'));
const fixtures=[[{"rolls":[5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5,5]},[15,30,45,60,75,90,105,120,135,150]],[{"rolls":[9,1,2,0,8,0,7,0,2,5,7,1,1,8,3,3,9,1,4,3]},[12,14,22,29,36,44,53,59,73,80]],[{"rolls":[4,6,4,1,9,0,6,1,0,7,3,3,4,6,8,2,9,1,7,3,4]},[14,19,28,35,42,48,66,85,102,116]],[{"rolls":[4,3,0,1,5,0,8,1,9,0,0,2,9,0,2,1,3,2,10,6,1]},[7,8,13,22,31,33,42,45,50,67]],[{"rolls":[0,4,6,4,1,4,9,1,9,1,9,1,1,9,10,7,0,7,3,2]},[4,15,20,39,58,69,89,106,113,125]],[{"rolls":[2,0,5,3,10,0,9,3,3,6,1,5,2,1,8,4,0,10,4,5]},[2,10,29,38,44,51,58,67,71,90]],[{"rolls":[10,7,2,5,1,9,1,2,7,0,2,8,2,3,5,3,7,4,4]},[19,28,34,46,55,57,70,78,92,100]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"lanesheet","input":{"rolls":[10,10,10,10,10,10,10,10,10,10,10,10]}}];
assert.deepEqual(cli(["--batch"],batch),[[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[30,60,90,120,150,180,210,240,270,300]]);
assert.deepEqual(help('lanesheet').fields,["rolls"]);
