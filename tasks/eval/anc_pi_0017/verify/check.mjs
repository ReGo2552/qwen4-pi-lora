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
const file=await import("node:url").then(m=>m.pathToFileURL(path.join(root,"import.mjs")).href);
const api=await import(file);
assert.deepEqual(api.describe("cast").columns,["scene","performer","stand-in","notes"]);
const rows=[["x","a;b"],["quote","a"+String.fromCharCode(34)+"b"]];
assert.deepEqual(api.readSheet(api.writeSheet(rows,"cast"),"cast"),rows,"existing export must round-trip through the repaired import");
const samples=[
  [
    "cast with separator",
    [],
    {
      "text": "S1;\"Mira; Jo\";Lee;ok\r\nS2;Uma;;\"Said \"\"yes\"\"\"\r\n",
      "profile": "cast"
    },
    [
      [
        "S1",
        "Mira; Jo",
        "Lee",
        "ok"
      ],
      [
        "S2",
        "Uma",
        "",
        "Said \"yes\""
      ]
    ]
  ],
  [
    "line break in field",
    [],
    {
      "text": "A,\"two\r\nrows\",X\r\nB,\",\",",
      "profile": "programme"
    },
    [
      [
        "A",
        "two\nrows",
        "X"
      ],
      [
        "B",
        ",",
        ""
      ]
    ]
  ],
  [
    "tab and empty row",
    [],
    {
      "text": "id\t\"tab\there\"\t\n\nx\ty\t",
      "profile": "subtitles"
    },
    [
      [
        "id",
        "tab\there",
        ""
      ],
      [
        ""
      ],
      [
        "x",
        "y",
        ""
      ]
    ]
  ],
  [
    "no source",
    [],
    {
      "text": "",
      "profile": "lights"
    },
    []
  ],
  [
    "trailing separator",
    [],
    {
      "text": ",,",
      "profile": "library"
    },
    [
      [
        "",
        "",
        ""
      ]
    ]
  ],
  [
    "escaped quote with delimiter",
    [],
    {
      "text": "\"\"\"door\"\", shut\",x",
      "profile": "scenes"
    },
    [
      [
        "\"door\", shut",
        "x"
      ]
    ]
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
