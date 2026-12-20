import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/hex-compass.mjs'));
const fixtures=[[{"cube":[-8,1,7],"turns":-13},[-1,-7,8]],[{"cube":[-8,9,-1],"turns":9},[8,-9,1]],[{"cube":[-1,-7,8],"turns":-7},[7,-8,1]],[{"cube":[6,-4,-2],"turns":-4},[-4,-2,6]],[{"cube":[-4,-1,5],"turns":-1},[1,-5,4]],[{"cube":[3,2,-5],"turns":2},[2,-5,3]],[{"cube":[-7,5,2],"turns":5},[-5,-2,7]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"hex-compass","input":{"cube":[1,-1,0],"turns":-1}}];
assert.deepEqual(cli(["--batch"],batch),[["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",[1,0,-1]]);
assert.deepEqual(help('hex-compass').fields,["cube","turns"]);
