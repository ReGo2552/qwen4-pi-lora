export function prepare({rows,budget}) {
  const pattern=rows.map(({cue,effect})=>{
    const matched=/^E6([0-9A-F])$/i.exec(effect??"");
    const number=matched?Number.parseInt(matched[1],16):null;
    const type=number===null?"note":number===0?"note":"loop";
    return {cue,type,count:number};
  });
  return {pattern,budget};
}
