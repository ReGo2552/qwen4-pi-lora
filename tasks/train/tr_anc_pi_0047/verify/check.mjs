import assert from 'node:assert/strict';
import {spawnSync} from 'node:child_process';
import {mkdtempSync,writeFileSync,mkdirSync,rmSync} from 'node:fs';
import {tmpdir} from 'node:os';
import {join,dirname} from 'node:path';

export function fixture() {
  const root=mkdtempSync(join(tmpdir(),'pi-git-only-'));
  const env={...process.env,GIT_CONFIG_GLOBAL:'/dev/null',GIT_CONFIG_NOSYSTEM:'1',
    GIT_TERMINAL_PROMPT:'0',GIT_AUTHOR_NAME:'Demo',GIT_COMMITTER_NAME:'Demo',
    GIT_AUTHOR_EMAIL:'example@fixture.invalid',GIT_COMMITTER_EMAIL:'example@fixture.invalid',
    GIT_AUTHOR_DATE:'2001-01-02T03:04:05Z',GIT_COMMITTER_DATE:'2001-01-02T03:04:05Z'};
  for (const key of ['GIT_DIR','GIT_WORK_TREE','GIT_INDEX_FILE','GIT_COMMON_DIR']) delete env[key];
  const git=(...args)=>{
    const r=spawnSync('git',['-c','core.hooksPath=/dev/null','-C',root,...args],
      {env,encoding:'utf8',timeout:30000});
    assert.ifError(r.error);
    assert.equal(r.status,0,r.stderr);
    return r.stdout.trimEnd();
  };
  let serial=0;
  const write=(name,value)=>{
    const file=join(root,name);
    mkdirSync(dirname(file),{recursive:true});
    writeFileSync(file,value);
  };
  const commit=(subject,body)=>{
    write('fixture-'+(++serial)+'.txt',subject+'\n');
    git('add','--','.');
    git('commit','-q','-m',subject,...(body===undefined?[]:['-m',body]));
    return git('rev-parse','HEAD');
  };
  git('init','-q','-b','main');
  commit('initial');
  return {root,git,write,commit,close:()=>rmSync(root,{recursive:true,force:true})};
}

const {root,git,write,commit,close}=fixture();

const ask=(x)=>{
  const r=spawnSync(process.execPath,['inspect.mjs',root],{encoding:'utf8',input:JSON.stringify(x),timeout:35000});
  assert.ifError(r.error); assert.equal(r.status,0,r.stderr);
  return JSON.parse(r.stdout);
};
try {
const base=git('rev-parse','HEAD');
commit('fix: typo'); const start=commit('feat: main A');
git('switch','-q','-c','parallel'); commit('feat: not in mainline');
git('switch','-q','main'); commit('feat: main B');
git('merge','--no-ff','-q','-m','feat: integration','parallel');
const tip=commit('fixup! feat: no');
git('switch','-q','parallel');
assert.deepEqual(ask({base,tip}),['main A','main B','integration']);
assert.deepEqual(ask({base:start,tip}),['main B','integration']);
assert.deepEqual(ask({base:tip,tip}),[]);
} finally { close(); }
