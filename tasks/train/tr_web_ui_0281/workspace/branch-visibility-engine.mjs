// Обход дерева макета: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  const visible=[];let cut=Infinity;for(const x of m.items){if(x.d>cut)continue;cut=Infinity;if(x.f!=="keep")cut=x.d;if(x.f==="keep")visible.push(x.key);}return visible.join("/")||"-";
}
