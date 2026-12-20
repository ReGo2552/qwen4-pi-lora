import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/snake-draw.mjs'));
const fixtures=[[{"teams":["A"],"pick":25},"A"],[{"teams":["Elm","Oak","Ash"],"pick":5007},"Ash"],[{"teams":["Elm","Oak","Ash","Beech"],"pick":5048},"Elm"],[{"teams":["Elm"],"pick":5089},"Elm"],[{"teams":["Elm","Oak"],"pick":5130},"Oak"],[{"teams":["Elm","Oak","Ash"],"pick":5171},"Oak"],[{"teams":["Elm","Oak","Ash","Beech"],"pick":5212},"Beech"]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"snake-draw","input":{"teams":["A","B","C"],"pick":4}}];
assert.deepEqual(cli(["--batch"],batch),["C",["b","a"],[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C"]);
assert.deepEqual(help('snake-draw').fields,["teams","pick"]);
