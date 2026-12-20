import {toMillis} from "./clock.mjs";
import {library} from "./library.mjs";
export function chapterAt(cues,positions) {
 const sorted=[...(cues ?? library)].sort((a,b)=>toMillis(a.start)-toMillis(b.start));
 return positions.map(raw=>{
  const target=toMillis(raw);
  let current=null;
  for(const entry of sorted){
   if(toMillis(entry.start)>=target)break;
   current=entry.id;
  }
  return current;
 });
}
