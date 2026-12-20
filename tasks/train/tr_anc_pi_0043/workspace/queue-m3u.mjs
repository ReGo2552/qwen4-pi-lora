// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  const tracks=[]; let pending=null;
  for (const raw of inputLines(text)) {
    const line=raw.trim();
    if (!line) continue;
    const meta=/^#EXTINF:(-?\d+),/.exec(line);
    if (meta) {pending=Number(meta[1]); continue;}
    if (line.startsWith('#')) continue;
    tracks.push({path:line,seconds:pending});
    pending=pending ?? null;
  }
  return tracks;
}
