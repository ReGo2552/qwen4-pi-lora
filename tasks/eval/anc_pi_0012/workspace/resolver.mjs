import {palette} from "./system.mjs";
export function lookupColor(name,overrides={}) {
 const all={...palette,...overrides};
 const own=(key)=>Object.hasOwn(all,key);
 if(!own(name))return null;
 let entry=all[name];
 if(entry.alias && own(entry.alias))entry=all[entry.alias];
 return entry.hex ?? null;
}
