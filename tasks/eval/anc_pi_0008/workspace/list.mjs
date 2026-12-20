import {readFileSync} from "node:fs";
const paths=readFileSync(0,"utf8").split("\n").filter(x=>x.startsWith("./"));
const rows=paths.map(x=>x.slice(2)).sort();
process.stdout.write(JSON.stringify(rows)+"\n");
