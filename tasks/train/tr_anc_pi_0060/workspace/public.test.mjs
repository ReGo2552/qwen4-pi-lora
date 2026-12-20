import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import { inspect } from './make-order-only.mjs';

assert.deepEqual(inspect(readFileSync('sample document.txt','utf8')), {"normal":["x y"],"orderOnly":["build"]});
assert.deepEqual(inspect("out: |"), {"normal":[],"orderOnly":[]});
console.log("make-order-only: public format checks passed");

import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join} from 'node:path';
import {spawnSync} from 'node:child_process';
import {readManifest} from './source.mjs';

// Check the actual command, with relative names resolved from a different directory.
const scratch=mkdtempSync(join(tmpdir(),'review-examples-'));
try {
  const source=readFileSync('sample document.txt','utf8');
  const names=['one piece.txt','two.txt','one piece.txt'];
  for (const name of names) writeFileSync(join(scratch,name),source);
  const manifest=join(scratch,'batch.json');
  writeFileSync(manifest,JSON.stringify(names));
  assert.deepEqual(readManifest(manifest),names.map(s=>join(scratch,s)));
  const result=spawnSync(process.execPath,['review.mjs','--manifest='+manifest,'--lines'],
    {encoding:'utf8',timeout:30000});
  assert.ifError(result.error);
  assert.equal(result.status,0,result.stderr);
  const rows=result.stdout.trim().split('\n').map(s=>JSON.parse(s));
  assert.deepEqual(rows.map(r=>r.source),names);
  assert.deepEqual(rows.map(r=>r.result),names.map(()=>inspect(source)));
  writeFileSync(manifest,'[0]');
  assert.throws(()=>readManifest(manifest),/nonempty filename/);
} finally {
  rmSync(scratch,{recursive:true,force:true});
}
