import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/chalk-walk.mjs'));
const fixtures=[[{"moves":[["U",2],["D",2]]},[0,1]],[{"moves":[["D",4],["L",0],["L",6]]},null],[{"moves":[["D",6],["D",1],["U",3],["L",0],["U",5],["U",4],["D",4],["D",4]]},[0,-6]],[{"moves":[["L",0],["U",6],["L",1],["R",4],["L",4],["L",1],["L",4]]},[0,6]],[{"moves":[["R",5],["U",3],["U",2],["U",5],["L",6],["R",0]]},null],[{"moves":[["D",2],["L",0],["D",1],["R",5],["R",1]]},null],[{"moves":[["U",3],["L",0],["L",1],["D",3]]},null]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"chalk-walk","input":{"moves":[["R",3],["U",1],["L",2],["D",3]]}}];
assert.deepEqual(cli(["--batch"],batch),[[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",["b","a"],[1,0]]);
assert.deepEqual(help('chalk-walk').fields,["moves"]);
