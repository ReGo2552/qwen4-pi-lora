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
    "0",
    [],
    [
      {
        "sku": "panel-1",
        "amount": 4
      }
    ],
    [
      {
        "sku": "panel-1",
        "boxes": 1,
        "grams": 51
      }
    ]
  ],
  [
    "1",
    [],
    [
      {
        "sku": "panel-1",
        "amount": 8
      },
      {
        "sku": "panel-1",
        "amount": 4
      }
    ],
    [
      {
        "sku": "panel-1",
        "boxes": 1,
        "grams": 115
      }
    ]
  ],
  [
    "2",
    [],
    [
      {
        "sku": "bracket-2",
        "amount": 17
      },
      {
        "sku": "panel-2",
        "amount": 1
      },
      {
        "sku": "x",
        "amount": 7
      },
      {
        "sku": "tray-1",
        "amount": 0
      }
    ],
    [
      {
        "sku": "bracket-2",
        "boxes": 2,
        "grams": 182
      },
      {
        "sku": "panel-2",
        "boxes": 1,
        "grams": 36
      }
    ]
  ],
  [
    "3",
    [],
    [
      {
        "sku": "gasket-8",
        "amount": 128
      }
    ],
    [
      {
        "sku": "gasket-8",
        "boxes": 2,
        "grams": 8212
      }
    ]
  ],
  [
    "4",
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

assert.deepEqual(parsed([],[{sku:"panel-1",amount:1.75},{sku:"bracket-1",amount:-1},{sku:"absent",amount:4}]),[],"quantities must be positive integers");
