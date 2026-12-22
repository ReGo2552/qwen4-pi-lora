// Предпросмотр CSS-анимации: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  return m.tick.map(t=>{
   let cycle=Math.floor(t),phase=t-cycle;
   if(t===m.iterations&&Number.isInteger(t)&&t>0){cycle--;phase=1;}
   const flip=m.dir==="reverse"||(m.dir==="alternate"&&cycle%2===1)||(m.dir==="alternate-reverse"&&cycle%2===1);
   return Math.round(100*(flip?1-phase:phase));
  }).join(" ");
}
