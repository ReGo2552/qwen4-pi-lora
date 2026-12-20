import {readFileSync} from "node:fs";
import { translate } from "./i18n.mjs";
const input = JSON.parse(readFileSync(0,"utf8"));
const result = translate(input.lang,input.key,input.vars);
process.stdout.write(JSON.stringify(result) + "\n");
