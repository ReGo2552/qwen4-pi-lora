import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
const runner = "palette-first.sh";
function check(args,input) {
  const r=spawnSync('bash',[runner,...args],{input,encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return r.stdout;
}
const cases=[[[[],["",null,"gold",""]],{"palette":["","gold"],"indices":[[],[0,null,1,0]]}],[[["z","a","m","a"]],{"palette":["z","a","m"],"indices":[[0,1,2,1]]}]];
for (const [v,out] of cases) assert.deepEqual(JSON.parse(check([],JSON.stringify(v))),out);
const dir=mkdtempSync(join(tmpdir(),'jq-card-'));
try {
  const name=join(dir,'input with spaces.jsonl');
  writeFileSync(name,cases.map(([v])=>JSON.stringify(v)).join('\n'));
  const text=check(['--file',name,'--lines'],'').trim();
  assert.deepEqual(text.split('\n').map(s=>JSON.parse(s)), cases.map(([,out])=>out));
} finally { rmSync(dir,{recursive:true,force:true}); }
