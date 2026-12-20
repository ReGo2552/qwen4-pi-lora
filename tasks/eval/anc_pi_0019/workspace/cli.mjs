import {readFileSync} from "node:fs";
import { replay } from "./editor.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = replay(input.initial,input.actions);
process.stdout.write(JSON.stringify(result) + "\n");
