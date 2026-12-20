import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {join,basename} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
const {inspect}=await import(pathToFileURL(join(process.cwd(),"disc-index.mjs")));
const cases=[["TRACK 01\nINDEX 01 00:01:74\nTRACK 03\nINDEX 02 00:02:11\nINDEX 01 01:02:03",[[1,149],[3,4653]]],["TRACK 04\rINDEX 01 00:00:00",[[4,0]]]];
for (const [text,want] of cases) assert.deepEqual(inspect(text),want);
const folder=mkdtempSync(join(tmpdir(),'pi-doc-'));
try {
  const paths=cases.map(([text],i)=>{
    const p=join(folder,'sample '+String(i)+'.txt');
    writeFileSync(p,text);
    return p;
  });
  const result=spawnSync('bash',['inspect.sh','--lines','--',...paths],{encoding:'utf8',timeout:35000});
  assert.ifError(result.error);
  assert.equal(result.status,0,result.stderr);
  assert.deepEqual(result.stdout.trimEnd().split('\n').map(s=>JSON.parse(s)),
    cases.map(([,want],i)=>({source:basename(paths[i]),result:want})));
} finally {
  rmSync(folder,{recursive:true,force:true});
}
