import {readFileSync} from "node:fs";
import {stagedLines} from "./stats.mjs";
const names=JSON.parse(readFileSync(0,"utf8"));
console.log(JSON.stringify(stagedLines(process.argv[2],names)));
