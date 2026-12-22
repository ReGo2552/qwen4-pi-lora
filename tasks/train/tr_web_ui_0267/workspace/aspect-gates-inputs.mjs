// Input notation for Адаптивные карточки иллюстраций.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [w,h]=nums(a);const keys=words(b).map(s=>{const [l,u,k]=s.split(":");return {l:l.split("/").map(Number),u:u.split("/").map(Number),k};});return {w,h,keys:keys.filter(t=>h>0)};
}
