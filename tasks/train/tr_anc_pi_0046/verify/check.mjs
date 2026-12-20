import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,rmSync} from 'node:fs';
import {join,basename} from 'node:path';
import {tmpdir} from 'node:os';
import {pathToFileURL} from 'node:url';
const {inspect}=await import(pathToFileURL(join(process.cwd(),"sidecar-marks.mjs")));
const cases=[["10:+u\n2:+a:b:c\n2:+a:b:c\n2:+z\n2:-z",[[2,["a:b:c"]],[10,["u"]]]],["4:-x\n3:+b\n3:+a\n3:-b",[[3,["a"]]]]];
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
