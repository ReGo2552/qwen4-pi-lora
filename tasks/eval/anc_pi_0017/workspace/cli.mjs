import {readFileSync} from "node:fs";
import { readSheet } from "./import.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = readSheet(input.text,input.profile);
process.stdout.write(JSON.stringify(result) + "\n");
