import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "shifts.sh"];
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
    "0",
    [],
    [
      {
        "desk": "B",
        "kind": "open",
        "minute": 7
      },
      {
        "desk": "B",
        "kind": "close",
        "minute": 17
      },
      {
        "desk": "B",
        "kind": "open",
        "minute": 11
      }
    ],
    [
      {
        "desk": "B",
        "minutes": 10
      }
    ]
  ],
  [
    "1",
    [],
    [
      {
        "desk": "A",
        "kind": "close",
        "minute": 6
      },
      {
        "desk": "B",
        "kind": "open",
        "minute": 2
      },
      {
        "desk": "A",
        "kind": "open",
        "minute": 1
      },
      {
        "desk": "B",
        "kind": "close",
        "minute": 4
      },
      {
        "desk": "A",
        "kind": "close",
        "minute": 8
      },
      {
        "desk": "B",
        "kind": "open",
        "minute": 10
      }
    ],
    [
      {
        "desk": "A",
        "minutes": 5
      },
      {
        "desk": "B",
        "minutes": 2
      }
    ]
  ],
  [
    "2",
    [],
    [
      {
        "desk": "A",
        "kind": "close",
        "minute": 8
      },
      {
        "desk": "C",
        "kind": "open",
        "minute": 0
      }
    ],
    [
      {
        "desk": "A",
        "minutes": 0
      },
      {
        "desk": "C",
        "minutes": 0
      }
    ]
  ],
  [
    "3",
    [],
    [],
    []
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
