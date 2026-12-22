// Animation frame turn wheel: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let queue=m.pending.slice();const frames=[];for(const c of m.commands){if(c==="tick"){const current=queue;queue=[];for(const key of current)queue.push(...(m.rules.get(key)||[]));frames.push(current.join(",")||"-");}else if(c.startsWith("cancel:")){let key=c.slice(7);queue=queue.slice(queue[0]===key?1:0);}}return frames.join("/");
}
