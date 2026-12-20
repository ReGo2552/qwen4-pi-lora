import {readFileSync} from "node:fs";
const names = readFileSync(0,"utf8").split("\0").filter(Boolean);
const modules = new Set();
for (const name of names) {
  const match = /^modules\/([^/]+)\/.+$/s.exec(name);
  if(match)modules.add(match[1]);
}
console.log(JSON.stringify([...modules].sort()));
