import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/peg-judge.mjs'));
const fixtures=[[{"solution":[],"guess":[]},{"placed":0,"near":0}],[{"solution":["Y","Y","Y"],"guess":["B","R","Y"]},{"placed":1,"near":0}],[{"solution":["B","B","Y","R"],"guess":["R","G","G","B"]},{"placed":0,"near":2}],[{"solution":["Y","B","B","R","R"],"guess":["G","Y","Y","Y","R"]},{"placed":1,"near":1}],[{"solution":["B","R","R","Y","B","B"],"guess":["G","G","Y","B","R","Y"]},{"placed":0,"near":3}],[{"solution":["G","R","Y","R","Y","R","B"],"guess":["G","B","G","Y","G","R","Y"]},{"placed":2,"near":3}],[{"solution":["Y","Y","Y","G","G","G","Y","B"],"guess":["R","G","R","Y","Y","Y","B","Y"]},{"placed":0,"near":6}]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"peg-judge","input":{"solution":["R","B","B","B"],"guess":["G","R","R","R"]}}];
assert.deepEqual(cli(["--batch"],batch),[[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",["b","a"],[1,3,4],["m","q"],{"placed":0,"near":1}]);
assert.deepEqual(help('peg-judge').fields,["solution","guess"]);
