const begin="<!-- stock:begin -->", end="<!-- stock:end -->";
export function refresh(text,items){
 const lf=text.includes("\r\n")?"\r\n":"\n";
 const rows=text.split(lf);
 const a=rows.findIndex(x=>x.includes(begin));
 const b=rows.findIndex((x,i)=>i>a && x.includes(end));
 if(a<0||b<0)return text;
 const listed=items.map(x=>"- "+x);
 return [...rows.slice(0,a+1),...listed,...rows.slice(b)].join("\n");
}
