// Input notation for Монитор записанных меток RadioText.
const words = text => String(text).trim().split(/\s+/).filter(Boolean);
const nums = text => words(text).map(Number);

export function decode(a,b) {
  const limit=Number(a);const events=words(b).map(token=>{const [key,pair]=token.split(":"),[tag,at]=key.split("/");return {tag:tag,at:Number(at),pair};});return {limit,events};
}
