export function prepare({tokens,vowels,onsets}) {
  const kinds=new Set(vowels),centers=[];
  for(let i=0;i<tokens.length;i++)
    if(kinds.has(tokens[i]) && i>0) centers.push(i);
  const legal=new Set(onsets.map(seq=>JSON.stringify(seq)));
  return {tokens,centers,legal};
}
