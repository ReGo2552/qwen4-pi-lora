export function calculate({rows,messages}){
  return rows.map(({adjusted,exact})=>{
    const category=adjusted===1?"one":"other";
    const key=Object.hasOwn(messages,exact)?exact:(Object.hasOwn(messages,category)?category:"other");
    return {key,text:messages[key].replaceAll("#",String(adjusted))};
  });
}
