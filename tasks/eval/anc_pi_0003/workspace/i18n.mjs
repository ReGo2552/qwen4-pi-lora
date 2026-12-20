import {readFileSync} from "node:fs";
const read = name => JSON.parse(readFileSync(new URL("./locales/"+name+".json",import.meta.url),"utf8"));
const bundles = {ru:read("ru"), en:read("en")};
export function translate(lang,key,vars={}) {
 const template = bundles[lang]?.[key] || bundles.en[key] || key;
 return template.replace(/\{([a-z]+)\}/g,(token,k)=>vars[k] ?? token);
}
