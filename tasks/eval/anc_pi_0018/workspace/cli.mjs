import {readFileSync} from "node:fs";
import { convert } from "./units.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = convert(input.value,input.from,input.to,input.kind);
process.stdout.write(JSON.stringify(result) + "\n");
