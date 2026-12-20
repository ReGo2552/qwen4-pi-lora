// Imported records are normalized once at the format boundary.
import { inputLines } from './source.mjs';

export function inspect(text) {
  let active=false, added=0, removed=0;
  for (const line of inputLines(text)) {
    if (line.startsWith('diff --git ')) {active=false; continue;}
    if (line.startsWith('@@ ')) {active=true; continue;}
    if (!active) continue;
    if (line.startsWith('+') && !line.startsWith('+++')) added++;
    if (line.startsWith('-')) removed++;
  }
  return {added,removed};
}
