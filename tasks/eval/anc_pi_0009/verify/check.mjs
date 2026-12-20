import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "editions.sh"];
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
    "withdrawn supersession",
    [],
    [
      {
        "story": "A",
        "revision": 4,
        "headline": "A-4",
        "state": "withdrawn"
      },
      {
        "story": "A",
        "revision": 2,
        "headline": "A-2",
        "state": "accepted"
      },
      {
        "story": "A",
        "revision": 1,
        "headline": "A-1",
        "state": "accepted"
      }
    ],
    [
      {
        "story": "A",
        "revision": 2,
        "headline": "A-2"
      }
    ]
  ],
  [
    "archive only",
    [],
    [
      {
        "story": "Z",
        "revision": 1,
        "headline": "Z-1",
        "state": "withdrawn"
      }
    ],
    []
  ],
  [
    "interleaved",
    [],
    [
      {
        "story": "B",
        "revision": 3,
        "headline": "B-3",
        "state": "accepted"
      },
      {
        "story": "A",
        "revision": 1,
        "headline": "A-1",
        "state": "accepted"
      },
      {
        "story": "A",
        "revision": 6,
        "headline": "A-6",
        "state": "withdrawn"
      },
      {
        "story": "B",
        "revision": 1,
        "headline": "B-1",
        "state": "withdrawn"
      }
    ],
    [
      {
        "story": "A",
        "revision": 1,
        "headline": "A-1"
      },
      {
        "story": "B",
        "revision": 3,
        "headline": "B-3"
      }
    ]
  ],
  [
    "empty",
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
