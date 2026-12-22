// Монитор записанных меток RadioText: compute the printable result without changing field values.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function calculate(m) {
  let current="",last="-";const buffer=new Map(),frames=[];for(const {tag,at,pair} of m.events){if(tag!==current){current=tag;buffer.clear();void 0;}if(at>=0&&at<m.limit)buffer.set(at,pair);let text="";for(let i=0;i<m.limit&&buffer.has(i);i++){text+=buffer.get(i);if(text.includes("#")){last=text.split("#")[0]||"-";break;}}frames.push(last);}return frames.join("/");
}
