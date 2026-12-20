import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/pegwheel.mjs'));
const fixtures=[[{"digits":[0],"bases":[5],"delta":-13},[2]],[{"digits":[1,1,0],"bases":[3,4,5],"delta":-173},[1,2,2]],[{"digits":[0,2,1],"bases":[3,4,5],"delta":21},[1,2,2]],[{"digits":[2,3,2],"bases":[3,4,5],"delta":215},[1,2,2]],[{"digits":[1,0,3],"bases":[3,4,5],"delta":-94},[2,1,4]],[{"digits":[0,1,4],"bases":[3,4,5],"delta":100},[2,1,4]],[{"digits":[2,2,0],"bases":[3,4,5],"delta":-209},[1,0,1]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"pegwheel","input":{"digits":[0,0,0],"bases":[2,6,10],"delta":-1}}];
assert.deepEqual(cli(["--batch"],batch),[{"used":[2,1,1],"remainder":1},"C",["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],[1,5,9]]);
assert.deepEqual(help('pegwheel').fields,["digits","bases","delta"]);
