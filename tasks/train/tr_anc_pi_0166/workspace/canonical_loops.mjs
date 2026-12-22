export function calculate({edges,links}) {
  const closed=[], used=new Set();
  for(const [id,nodes] of edges){
    if(used.has(id))continue;
    let ring=[...nodes];used.add(id);
    while(ring.at(-1)!==ring[0]){
      const tail=ring.at(-1),next=(links.get(tail)??[]).find(k=>!used.has(k));
      if(next===undefined)break;
      used.add(next);let way=[...edges.get(next)];
      if(way[0]!==tail)way.reverse();
      ring.push(...way.slice(1));
    }
    if(ring.at(-1)!==ring[0])continue;
    ring.pop();
    const lo=ring.indexOf([...ring].sort()[0]);
    const f=ring.map((_,i)=>ring[(lo+i)%ring.length]);
    const b=ring.map((_,i)=>ring[(lo-i+ring.length)%ring.length]);
    closed.push(f.join("\u0000")<=b.join("\u0000") ? f : f);
  }
  return closed.sort((a,b)=>a.join("\u0000")<b.join("\u0000")?-1:1);
}
