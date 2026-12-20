import {query} from './query.mjs';
// Value adapter hook.

export function report(repo,input) {
  const raw=query(repo,['rev-list','--left-right','--count',input.left+'...'+input.right,'--']).text;
  const [leftOnly,rightOnly]=raw.trim().split(/\s+/).map(Number);
  const relation=leftOnly ? 'left-ahead' : rightOnly ? 'right-ahead' : 'same';
  return {leftOnly,rightOnly,relation};
}
