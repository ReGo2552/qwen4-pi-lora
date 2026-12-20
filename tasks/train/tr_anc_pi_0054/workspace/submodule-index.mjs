import {query} from './query.mjs';

export function report(repo,input) {
  const entries=query(repo,['config','--null','--file','.gitmodules','--get-regexp','^submodule\\..*\\.path$'],{allow:[1]}).text;
  return entries.split('\0').filter(Boolean).map(row=>{
    const line=row.indexOf('\n');
    const key=row.slice(0,line);
    const name=key.split('.')[1];
    return {name,path:row.slice(line+1)};
  });
}
