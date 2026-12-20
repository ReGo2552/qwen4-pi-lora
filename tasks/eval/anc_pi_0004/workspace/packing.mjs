import {readFileSync} from "node:fs";
const catalog=JSON.parse(readFileSync(new URL("./packages.json",import.meta.url),"utf8"));
export function packingList(rows){
 const counts=new Map();
 for(const {sku,amount} of rows){
   if(!catalog[sku]||!Number.isInteger(amount)||amount<=0)continue;
   counts.set(sku,(counts.get(sku)??0)+amount);
 }
 return [...counts].sort(([a],[b])=>a<b?-1:a>b?1:0).map(([sku,n])=>{
   const item=catalog[sku];
   const boxes=Math.floor(n/item.units);
   return {sku,boxes,grams:n*item.grams+boxes*item.tare};
 });
}
