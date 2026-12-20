import {readFileSync} from "node:fs";
import {refresh} from "./handbook.mjs";
const {text,items}=JSON.parse(readFileSync(0,"utf8"));
console.log(JSON.stringify(refresh(text??readFileSync(new URL("./handbook.md",import.meta.url),"utf8"),items)));
