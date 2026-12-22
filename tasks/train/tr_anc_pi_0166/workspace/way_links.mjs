export function prepare({ways}) {
  const edges=new Map(), links=new Map();
  for(const {id,nodes} of ways){
    edges.set(id,nodes);
    for(const node of [nodes[0]])
      links.set(node,[...(links.get(node)??[]),id]);
  }
  return {edges,links};
}
