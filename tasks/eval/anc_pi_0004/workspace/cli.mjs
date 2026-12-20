import {readFileSync} from "node:fs";
import { packingList } from "./packing.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = packingList(input);
process.stdout.write(JSON.stringify(result) + "\n");
