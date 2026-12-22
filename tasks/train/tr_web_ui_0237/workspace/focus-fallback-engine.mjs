// Вложенные окна: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let now=m.focus;const stack=[],alive=new Set(m.order),out=[];for(const {type,key} of m.events){if(type==="hide")alive.delete(key);else if(type==="show")alive.add(key);else if(type==="open"){stack.push(now);now=key;}else if(type==="close"){if(stack.length){const prior=stack.shift();now=alive.has(prior)?prior:m.order.find(x=>alive.has(x))||"-";}out.push(now);}}return out.join(" ");
}
