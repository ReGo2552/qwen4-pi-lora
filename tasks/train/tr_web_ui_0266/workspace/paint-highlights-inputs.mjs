// Input notation for Порядок подсветок.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const regs=new Map();let seq=0;for(const item of words(a)){const [op,k,p]=item.split(":");if(op==="del")regs.delete(k);else{const old=regs.get(k);regs.set(k,{k,p:Number(p),n:seq++});}}return {regs,active:Array.from(new Set(words(b)))};
}
