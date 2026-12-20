import {readFileSync} from "node:fs";
import { lookup } from "./patches.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = lookup(input.program,input.numbering);
process.stdout.write(JSON.stringify(result) + "\n");
