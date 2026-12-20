import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["node", "cli.mjs"];
function run(args=[], input="", cwd=root, env={}) {
  const proc=spawnSync(cmd[0],[...cmd.slice(1),...args],{cwd,input,encoding:"utf8",timeout:5000,env:{...process.env,...env}});
  if(proc.error)throw proc.error;
  assert.equal(proc.status,0,`command failed: ${proc.stderr}
${proc.stdout}`);
  return proc.stdout;
}
function parsed(args=[],value={},cwd=root) { return JSON.parse(run(args,JSON.stringify(value),cwd)); }
const dir=fs.mkdtempSync(path.join(os.tmpdir(),"stage-snapshot-"));
const env={...process.env,GIT_AUTHOR_NAME:"Fixture",GIT_AUTHOR_EMAIL:"fixture@example.invalid",GIT_COMMITTER_NAME:"Fixture",GIT_COMMITTER_EMAIL:"fixture@example.invalid",GIT_CONFIG_GLOBAL:"/dev/null",GIT_CONFIG_NOSYSTEM:"1",GIT_TERMINAL_PROMPT:"0",LC_ALL:"C"};
const git=(...args)=>{const p=spawnSync("git",["-C",dir,"-c","core.hooksPath=/dev/null",...args],{env,encoding:"utf8"});assert.equal(p.status,0,p.stderr);return p.stdout;};
const write=(k,s)=>fs.writeFileSync(path.join(dir,k),s);
const read=names=>JSON.parse(run([dir],JSON.stringify(names),root,env));
const row=(file,lines)=>({file,lines});
try {
 git("init","-q");write("memo.txt","HEAD edition");write("lost.txt","removed");git("add","--all");git("commit","-qm","edition");
 write("memo.txt","same part\nnew part\n");write("zero length.txt","");write("last mark.txt","one\ntwo\nthree");
 git("add","--","memo.txt","zero length.txt","last mark.txt");git("rm","-q","--","lost.txt");
 write("memo.txt","A\nB\nC\nD");write("zero length.txt","local");write("scratch.txt","untracked");write("lost.txt","untracked reappearance");
 const before=git("status","--porcelain=v1","-z");
 assert.deepEqual(read(["memo.txt"]),[row("memo.txt",2)],"must report index blob, not HEAD or the working file");
 fs.unlinkSync(path.join(dir,"last mark.txt"));
 const beforeDeleted=git("status","--porcelain=v1","-z");
 assert.deepEqual(read(["last mark.txt","zero length.txt","scratch.txt","lost.txt","memo.txt","memo.txt"]),[row("last mark.txt",3),row("zero length.txt",0),row("scratch.txt",null),row("lost.txt",null),row("memo.txt",2),row("memo.txt",2)]);
 assert.deepEqual(read([]),[]);
 assert.notEqual(before,beforeDeleted);
 assert.equal(git("status","--porcelain=v1","-z"),beforeDeleted,"do not update index or working tree");
} finally{fs.rmSync(dir,{recursive:true,force:true});}
