import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {join,basename} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
const {inspect}=await import(pathToFileURL(join(process.cwd(),"bitmap-p1.mjs")));
const cases=[["P1\n#text\n3 2\n0 1 # inline\n 1 1\n0 0",[".##","#.."]],["P1\r2\t2\r1 0 0 1",["#.",".#"]]];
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
