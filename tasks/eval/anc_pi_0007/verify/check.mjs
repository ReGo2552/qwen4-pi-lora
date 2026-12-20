import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "changed.sh"];
function run(args=[], input="", cwd=root, env={}) {
  const proc=spawnSync(cmd[0],[...cmd.slice(1),...args],{cwd,input,encoding:"utf8",timeout:5000,env:{...process.env,...env}});
  if(proc.error)throw proc.error;
  assert.equal(proc.status,0,`command failed: ${proc.stderr}
${proc.stdout}`);
  return proc.stdout;
}
function parsed(args=[],value={},cwd=root) { return JSON.parse(run(args,JSON.stringify(value),cwd)); }
const dir=fs.mkdtempSync(path.join(os.tmpdir(),"anchor-git-"));
const env={...process.env,GIT_AUTHOR_NAME:"Fixture",GIT_AUTHOR_EMAIL:"fixture@example.invalid",GIT_COMMITTER_NAME:"Fixture",GIT_COMMITTER_EMAIL:"fixture@example.invalid",GIT_CONFIG_GLOBAL:"/dev/null",GIT_CONFIG_NOSYSTEM:"1",GIT_TERMINAL_PROMPT:"0",LC_ALL:"C"};
const git=(...args)=>{ const p=spawnSync("git",["-C",dir,"-c","core.hooksPath=/dev/null",...args],{env,encoding:"utf8"});assert.equal(p.status,0,p.stderr);return p.stdout.trim(); };
const write=(k,s)=>{let p=path.join(dir,k);fs.mkdirSync(path.dirname(p),{recursive:true});fs.writeFileSync(p,s);};
const snap=msg=>{git("add","--all");git("commit","-qm",msg);return git("rev-parse","HEAD");};
git("init","-q");
try {
 write("modules/audio/mix.txt","0");write("modules/old one/x.txt","old");write("README","baseline");
 const first=snap("base");
 write("modules/audio/mix.txt","1");write("modules/new one/x.txt","moved");
 fs.unlinkSync(path.join(dir,"modules","old one","x.txt"));write("README","edition two");
 const second=snap("tip");
 write("modules/after/tag.txt","later");const third=snap("later");
 write("modules/audio/mix.txt","uncommitted");write("modules/untracked/file","none");
 const before=git("status","--porcelain");
 const list=(a,b)=>JSON.parse(run([dir,a,b],"",root,env));
 assert.deepEqual(list(first,second),["audio","new one","old one"],"compare the two requested commits, not the current working tree");
 assert.deepEqual(list(second,third),["after"]);
 assert.deepEqual(list(third,third),[]);
 assert.deepEqual(list(second,first),["audio","new one","old one"]);
 assert.equal(git("status","--porcelain"),before,"fixture must not be modified");
} finally {fs.rmSync(dir,{recursive:true,force:true});}
