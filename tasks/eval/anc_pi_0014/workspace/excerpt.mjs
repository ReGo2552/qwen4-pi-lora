// Local source view: break all lines at LF and normalize Windows CRLF.
export function excerpt(text,from,to) {
 const lines=text.replace(/\r\n/g,"\n").split("\n");
 const output=[];
 for(let row=from[0];row<=to[0];row++){
   const line=lines[row];
   let a=row===from[0]?from[1]:0;
   let b=row===to[0]?to[1]:line.length;
   output.push(line.slice(a,b));
 }
 return output.join("\n");
}
