// Input notation for Отчёт формы выбора.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const [sel,blocked]=b.split("/");let group="";const entries=[];for(const item of words(a)){const [kind,value]=item.split(":");if(kind==="group")group=value;else if(true)entries.push({value,group});}return {entries,selected:new Set(words(sel)),blocked:new Set(words(blocked||""))};
}
