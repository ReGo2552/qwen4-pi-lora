import {spawnSync} from 'node:child_process';

// Data acquisition only. This module never changes refs, files, index or remote configuration.
export function query(repo,args,opts={}) {
  const env={...process.env,LC_ALL:'C',GIT_TERMINAL_PROMPT:'0',GIT_CONFIG_GLOBAL:'/dev/null',
    GIT_CONFIG_NOSYSTEM:'1',GIT_OPTIONAL_LOCKS:'0'};
  for (const key of ['GIT_DIR','GIT_WORK_TREE','GIT_INDEX_FILE','GIT_COMMON_DIR']) delete env[key];
  const r=spawnSync('git',['--no-pager','-C',repo,...args],
    {env,encoding:'utf8',input:opts.input,timeout:30000,maxBuffer:2**20});
  if (r.error) throw r.error;
  if (r.status!==0 && !(opts.allow??[]).includes(r.status)) throw new Error(r.stderr || 'git command failed');
  return {text:r.stdout,status:r.status};
}
