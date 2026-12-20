// Only opening and closing fences at the start of a line are recognized.
export function sectionTitles(md){
 const titles=[];
 let fenced=0;
 for(const line of md.replace(/\r\n/g,"\n").split("\n")){
   const open=/^(`{3,})(?:[^`]*)$/.exec(line);
   if(!fenced && open){ fenced=open[1].length; continue; }
   if(fenced && /^`{3,} *$/.test(line)){ fenced=0; continue; }
   if(fenced)continue;
   const match=/^## +(.+?) *$/.exec(line);
   if(match)titles.push(match[1]);
 }
 return titles;
}
