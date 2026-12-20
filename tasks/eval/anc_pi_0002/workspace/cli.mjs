import {readFileSync} from "node:fs";
import { hoursOn } from "./hours.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = hoursOn(input.date);
process.stdout.write(JSON.stringify(result) + "\n");
