import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "index.sh"];
function run(args=[], input="", cwd=root, env={}) {
  const proc=spawnSync(cmd[0],[...cmd.slice(1),...args],{cwd,input,encoding:"utf8",timeout:5000,env:{...process.env,...env}});
  if(proc.error)throw proc.error;
  assert.equal(proc.status,0,`command failed: ${proc.stderr}
${proc.stdout}`);
  return proc.stdout;
}
function parsed(args=[],value={},cwd=root) { return JSON.parse(run(args,JSON.stringify(value),cwd)); }
const tmp=fs.mkdtempSync(path.join(os.tmpdir(),"anchor-list-"));
try{
 const dirs=["June tab","Archive","nested/quiet"];
 for(const d of dirs)fs.mkdirSync(path.join(tmp,d),{recursive:true});
 const files=["June tab/two teams.csv","Archive/tabs\twork.csv","Archive/split\nrow.csv","nested/quiet/final.csv","old.CSV","abc.csv.bak","June tab/empty.txt",".internal.csv","dash - two.csv"];
 for(const n of files)fs.writeFileSync(path.join(tmp,n),"x");
 const result=JSON.parse(run([tmp]));
 assert.deepEqual(result,files.filter(n=>n.endsWith(".csv")).sort(),"relative filenames must round-trip without splitting at line breaks");
 fs.unlinkSync(path.join(tmp,"Archive","split\nrow.csv"));
 assert.equal(JSON.parse(run([tmp])).length,5);
} finally {fs.rmSync(tmp,{recursive:true,force:true});}
