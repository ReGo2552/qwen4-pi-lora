import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {join,basename} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
const {inspect}=await import(pathToFileURL(join(process.cwd(),"dot-brush.mjs")));
const cases=[["SIZE 3 2\nMARK 0 0\nMARK 2 1\nSHIFT -1 0\nSHIFT 1 0",["...","..#"]],["SIZE 2 1\nMARK 1 0\nWIPE 1 0",[".."]]];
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
