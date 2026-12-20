import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {writeFileSync,mkdtempSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
const runner = "needle-spool.sh";
function check(args,input) {
  const r=spawnSync('bash',[runner,...args],{input,encoding:'utf8',timeout:35000});
  assert.ifError(r.error);
  assert.equal(r.status,0,r.stderr);
  return r.stdout;
}
const cases=[[[{"kind":"stitch","count":2},{"kind":"spool","color":"gold"},{"kind":"stitch","count":2}],["gold","gold"]],[[{"kind":"spool","color":"b"},{"kind":"stitch","count":0},{"kind":"spool","color":"a"},{"kind":"stitch","count":1},{"kind":"cut"},{"kind":"stitch","count":5}],["a"]]];
for (const [v,out] of cases) assert.deepEqual(JSON.parse(check([],JSON.stringify(v))),out);
const dir=mkdtempSync(join(tmpdir(),'jq-card-'));
try {
  const name=join(dir,'input with spaces.jsonl');
  writeFileSync(name,cases.map(([v])=>JSON.stringify(v)).join('\n'));
  const text=check(['--file',name,'--lines'],'').trim();
  assert.deepEqual(text.split('\n').map(s=>JSON.parse(s)), cases.map(([,out])=>out));
} finally { rmSync(dir,{recursive:true,force:true}); }
