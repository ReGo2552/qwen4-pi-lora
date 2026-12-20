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
    "display-1",
    [],
    {
      "program": 1,
      "numbering": "display"
    },
    {
      "program": 0,
      "family": "keys",
      "name": "Grand Piano"
    }
  ],
  [
    "wire-0",
    [],
    {
      "program": 0,
      "numbering": "wire"
    },
    {
      "program": 0,
      "family": "keys",
      "name": "Grand Piano"
    }
  ],
  [
    "display-8",
    [],
    {
      "program": 8,
      "numbering": "display"
    },
    {
      "program": 7,
      "family": "keys",
      "name": "Clavinet"
    }
  ],
  [
    "display-9",
    [],
    {
      "program": 9,
      "numbering": "display"
    },
    {
      "program": 8,
      "family": "mallets",
      "name": "Celesta"
    }
  ],
  [
    "wire-57",
    [],
    {
      "program": 57,
      "numbering": "wire"
    },
    {
      "program": 57,
      "family": "brass",
      "name": "Trombone"
    }
  ],
  [
    "display-128",
    [],
    {
      "program": 128,
      "numbering": "display"
    },
    {
      "program": 127,
      "family": "effects",
      "name": "Gunshot FX"
    }
  ],
  [
    "display-0",
    [],
    {
      "program": 0,
      "numbering": "display"
    },
    null
  ],
  [
    "wire-128",
    [],
    {
      "program": 128,
      "numbering": "wire"
    },
    null
  ],
  [
    "display-12.5",
    [],
    {
      "program": 12.5,
      "numbering": "display"
    },
    null
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
