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
    "first boundary",
    [],
    {
      "cues": [
        {
          "id": "out",
          "start": "01:00:00.1"
        },
        {
          "id": "in",
          "start": "00:12:07.51"
        },
        {
          "id": "cut",
          "start": "00:12:07.522"
        }
      ],
      "positions": [
        "00:12:07.51",
        "00:12:07.52",
        "00:12:07.522",
        "00:12:07.509",
        "01:00:00.100",
        "02:00:00.5"
      ]
    },
    [
      "in",
      "in",
      "cut",
      null,
      "out",
      "out"
    ]
  ],
  [
    "built-in boundary",
    [],
    {
      "positions": [
        "00:00:00.500",
        "00:19:15.452",
        "00:00:00.000",
        "02:44:36.543"
      ]
    },
    [
      "orchard-setup",
      "arcade-setup",
      null,
      "greenhouse-transition"
    ]
  ],
  [
    "empty manifest",
    [],
    {
      "cues": [],
      "positions": [
        "00:00:00.0"
      ]
    },
    [
      null
    ]
  ],
  [
    "no queries",
    [],
    {
      "cues": [
        {
          "id": "out",
          "start": "01:00:00.1"
        },
        {
          "id": "in",
          "start": "00:12:07.51"
        },
        {
          "id": "cut",
          "start": "00:12:07.522"
        }
      ],
      "positions": []
    },
    []
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}

const {pathToFileURL}=await import("node:url");
const {toMillis}=await import(pathToFileURL(path.join(root,"clock.mjs")).href);
for (const [label,ms] of [["10:02:01.1",36121100],["00:00:00.01",10],["00:00:00.001",1],["00:01:00.000",60000]])
 assert.equal(toMillis(label),ms,label);
