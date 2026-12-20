import {readFileSync} from "node:fs";
import { chapterAt } from "./chapters.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = chapterAt(input.cues,input.positions);
process.stdout.write(JSON.stringify(result) + "\n");
