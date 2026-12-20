import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["node", "cli.mjs"];
function run(args=[], input="", cwd=root, env={}) {
  const proc=spawnSync(cmd[0],[...cmd.slice(1),...args],{cwd,input,encoding:"utf8",timeout:5000,env:{...process.env,...env}});
  if(proc.error)throw proc.error;
  assert.equal(proc.status,0,`command failed: ${proc.stderr}
${proc.stdout}`);
  return proc.stdout;
}
function parsed(args=[],value={},cwd=root) { return JSON.parse(run(args,JSON.stringify(value),cwd)); }

const samples=[
  [
    "emptyview",
    [],
    {
      "lang": "ru",
      "key": "emptyview",
      "vars": {}
    },
    ""
  ],
  [
    "count",
    [],
    {
      "lang": "ru",
      "key": "count",
      "vars": {
        "n": 0
      }
    },
    "0 из 0"
  ],
  [
    "save",
    [],
    {
      "lang": "de",
      "key": "save",
      "vars": {}
    },
    "Save"
  ],
  [
    "theme",
    [],
    {
      "lang": "ru",
      "key": "theme",
      "vars": {}
    },
    "Theme"
  ],
  [
    "updated",
    [],
    {
      "lang": "ru",
      "key": "updated",
      "vars": {}
    },
    "Обновлено: {when}"
  ],
  [
    "missing",
    [],
    {
      "lang": "en",
      "key": "missing",
      "vars": {}
    },
    "missing"
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
