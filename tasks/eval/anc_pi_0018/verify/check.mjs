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
const checks=[
 [32,"degF","degC","absolute",0],[-40,"degF","degC","absolute",-40],[100,"degC","degF","absolute",212],
 [10,"degC","degF","delta",18],[-18,"degF","degC","delta",-10],[5,"K","degC","delta",5],
 [491.67,"degR","K","absolute",273.15],[1,"ft","in","delta",12],[1,"MiB","KiB","absolute",1024],
 [14,"h","ft","absolute",null],[12,"unknown","m","delta",null]];
for(const [v,a,b,k,want] of checks){
 const input={value:v,from:a,to:b,kind:k};
 const got=parsed([],input);
 if(want===null)assert.equal(got,null);
 else assert.ok(typeof got==="number"&&Math.abs(got-want)<=1e-8*Math.max(1,Math.abs(want)),JSON.stringify(input)+": got "+got+"; expected "+want);
}
const defaultAbsolute=parsed([],{value:0,from:"degC",to:"K"});
assert.ok(Math.abs(defaultAbsolute-273.15)<1e-9);
for(const value of [-25.5,0,13.2,46]) {
 const got=parsed([],{value,from:"degF",to:"K",kind:"delta"});
 assert.ok(Math.abs(got-value*5/9)<1e-8);
}

for(const value of ["32",null,false]) assert.equal(parsed([],{value,from:"degF",to:"degC"}),null,"readings must be numbers");
