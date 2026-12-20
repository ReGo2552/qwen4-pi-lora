import {readFileSync} from "node:fs";
import { sectionTitles } from "./headings.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = sectionTitles(input.md);
process.stdout.write(JSON.stringify(result) + "\n");
