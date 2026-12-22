// Input notation for Animation frame turn wheel.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const rules=new Map(),commands=[];for(const x of words(b)){if(x.startsWith("when:")){const [src,dest]=x.slice(5).split(">");const list=rules.get(src)||[];list.unshift(dest);rules.set(src,list);}else commands.push(x);}return {pending:words(a),rules,commands};
}
