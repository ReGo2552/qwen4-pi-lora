import {readFileSync} from "node:fs";
import { plan } from "./planner.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = plan(input.targets,input.graph);
process.stdout.write(JSON.stringify(result) + "\n");
