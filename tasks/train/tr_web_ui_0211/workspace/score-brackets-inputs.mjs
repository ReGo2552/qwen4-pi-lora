// Input notation for Скобы скрытых станов.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const states=words(a), groups=words(b).map(v=>{const [l,h,s]=v.split(":");return [Number(l)-1,Number(h),s];});return {visible:states.flatMap((s,i)=>s==="show"?[i]:[]),groups};
}
