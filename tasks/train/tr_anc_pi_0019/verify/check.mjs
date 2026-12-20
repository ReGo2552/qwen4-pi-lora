import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/pass-the-token.mjs'));
const fixtures=[[{"queue":["a","a","b"],"offset":0,"skip":2},["a","a","b"]],[{"queue":["F","F","E","D","D","F"],"offset":15,"skip":6},["E","D","F","D","F","F"]],[{"queue":["D","B","F","A","E","F","A"],"offset":-6,"skip":3},["A","A","F","D","F","B","E"]],[{"queue":["F","C","A","C","B","F","F","F"],"offset":4,"skip":11},["F","A","F","C","F","C","B","F"]],[{"queue":["C"],"offset":14,"skip":8},["C"]],[{"queue":["D","B"],"offset":-7,"skip":5},["B","D"]],[{"queue":["E","D","A"],"offset":3,"skip":2},["D","E","A"]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"pass-the-token","input":{"queue":["A","B","C"],"offset":-1,"skip":1}}];
assert.deepEqual(cli(["--batch"],batch),[{"used":[2,1,1],"remainder":1},"C",["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],["C","A","B"]]);
assert.deepEqual(help('pass-the-token').fields,["queue","offset","skip"]);
