import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
function cli(args,input) {
  const r=spawnSync(process.execPath,['cli.mjs',...args],{input:JSON.stringify(input),encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
}
const { run, help } = await import(new URL('file:'+process.cwd()+'/letterpress-rack.mjs'));
const fixtures=[[{"words":["Z",""],"points":{},"bonus":{"Z":0}},[0,0]],[{"words":["A?","?A??A","AA"],"points":{"A":0,"B":5,"?":5},"bonus":{"AB":2}},[0,0,0]],[{"words":["","AB","B?C"],"points":{"A":1,"B":4,"?":5},"bonus":{"AB":2}},[0,10,4]],[{"words":["","BA","AC?C"],"points":{"A":2,"B":3,"?":5},"bonus":{"AB":2}},[0,5,2]],[{"words":["?A","","CBBC"],"points":{"A":3,"B":2,"?":5},"bonus":{"AB":2}},[3,0,4]],[{"words":["C?","A",""],"points":{"A":4,"B":1,"?":5},"bonus":{"AB":2}},[0,4,0]],[{"words":["A","ACCCC","AC?"],"points":{"A":5,"B":0,"?":5},"bonus":{"AB":2}},[5,5,5]]];
for(const [v,answer] of fixtures) assert.deepEqual(run(v),answer);
const batch = [{"name":"board.rays","input":{"length":7,"start":2,"occupied":[0,5]}},{"name":"score.tie","input":{"scores":[["m",4],["a",2],["q",4]]}},{"name":"table.hands","input":{"deck":["a","b","c","d"],"players":3}},{"name":"score.gaps","input":{"totals":[4,7,6,9]}},{"name":"table.cut","input":{"stack":["red","blue","lime"],"first":"blue"}},{"name":"table.chips","input":{"value":28,"coins":[10,5,2]}},{"name":"turn.clock","input":{"seats":["A","B","C"],"expired":["B"],"current":"A"}},{"name":"table.reserve","input":{"request":["a","b","a"],"hand":["a"]}},{"name":"letterpress-rack","input":{"words":["A?","AA"],"points":{"A":3,"?":9},"bonus":{"A?":2}}}];
assert.deepEqual(cli(["--batch"],batch),[[1,3,4],["m","q"],[["a","d"],["b"],["c"]],[4,3,-1,3],["blue","lime","red"],{"used":[2,1,1],"remainder":1},"C",["b","a"],[6,6]]);
assert.deepEqual(help('letterpress-rack').fields,["words","points","bonus"]);
