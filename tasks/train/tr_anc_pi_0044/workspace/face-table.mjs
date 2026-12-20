// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';
// Optional field decoder.

export function inspect(text) {
  let count=0;
  const faces=[];
  for (const record of inputLines(text)) {
    const [tag,...items]=record.trim().split(/\s+/);
    if (tag==='v') {count++; continue;}
    if (tag==='f') faces.push(items.map(token=>Number(token.split('/')[0])-1));
  }
  return faces;
}
