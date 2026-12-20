// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const lines=inputLines(text).map(s=>s.split('!')[0].trim()).filter(Boolean);
  if (!lines.length) return [];
  const count=Number(lines[1]);
  return lines.slice(2,2+count).map(line=>{
    const token=line.split(/\s+/)[0];
    if (!token.includes('/')) return {cents:Number(token)};
    const [a,b='1']=token.split('/');
    return {ratio:[Number(a),Number(b)]};
  });
}
