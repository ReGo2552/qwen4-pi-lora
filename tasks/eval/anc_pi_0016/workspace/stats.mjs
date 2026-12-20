import fs from "node:fs";
import path from "node:path";
import {spawnSync} from "node:child_process";
export function stagedLines(repo,names) {
 return names.map(file=>{
   const available=spawnSync("git",["-C",repo,"ls-files","--error-unmatch","--",file],{encoding:"utf8"});
   if(available.status!==0)return {file,lines:null};
   const text=fs.readFileSync(path.join(repo,file),"utf8");
   const lines=text.length===0?0:text.split("\n").length-Number(text.endsWith("\n"));
   return {file,lines};
 });
}
