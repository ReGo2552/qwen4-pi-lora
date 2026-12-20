import {readFileSync} from "node:fs";
import {excerpt} from "./excerpt.mjs";
const {text,from,to}=JSON.parse(readFileSync(0,"utf8"));
const source=text ?? readFileSync(new URL("./example/cues.txt",import.meta.url),"utf8");
console.log(JSON.stringify(excerpt(source,from,to)));
