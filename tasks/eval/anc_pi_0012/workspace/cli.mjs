import {readFileSync} from "node:fs";
import {lookupColor} from "./resolver.mjs";
const {names,overrides}=JSON.parse(readFileSync(0,"utf8"));
console.log(JSON.stringify(names.map(name=>lookupColor(name,overrides))));
