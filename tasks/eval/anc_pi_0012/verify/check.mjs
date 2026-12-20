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
    "supplied chain",
    [],
    {
      "names": [
        "link.label",
        "link.base",
        "cobalt.3",
        "nope"
      ]
    },
    [
      "#233256",
      "#233256",
      "#233256",
      null
    ]
  ],
  [
    "overlay",
    [],
    {
      "names": [
        "x",
        "y",
        "page.label"
      ],
      "overrides": {
        "x": {
          "alias": "y"
        },
        "y": {
          "alias": "page.label"
        },
        "paper.3": {
          "hex": "#f0ab12"
        }
      }
    },
    [
      "#f0ab12",
      "#f0ab12",
      "#f0ab12"
    ]
  ],
  [
    "cycle/dangling",
    [],
    {
      "names": [
        "one",
        "two",
        "self",
        "lost",
        "good"
      ],
      "overrides": {
        "one": {
          "alias": "two"
        },
        "two": {
          "alias": "one"
        },
        "self": {
          "alias": "self"
        },
        "lost": {
          "alias": "gone"
        },
        "good": {
          "hex": "#113355"
        }
      }
    },
    [
      null,
      null,
      null,
      null,
      "#113355"
    ]
  ],
  [
    "long chain",
    [],
    {
      "names": [
        "n0",
        "n16"
      ],
      "overrides": {
        "n0": {
          "alias": "n1"
        },
        "n1": {
          "alias": "n2"
        },
        "n2": {
          "alias": "n3"
        },
        "n3": {
          "alias": "n4"
        },
        "n4": {
          "alias": "n5"
        },
        "n5": {
          "alias": "n6"
        },
        "n6": {
          "alias": "n7"
        },
        "n7": {
          "alias": "n8"
        },
        "n8": {
          "alias": "n9"
        },
        "n9": {
          "alias": "n10"
        },
        "n10": {
          "alias": "n11"
        },
        "n11": {
          "alias": "n12"
        },
        "n12": {
          "alias": "n13"
        },
        "n13": {
          "alias": "n14"
        },
        "n14": {
          "alias": "n15"
        },
        "n15": {
          "alias": "n16"
        },
        "n16": {
          "alias": "n17"
        },
        "n17": {
          "hex": "#010203"
        }
      }
    },
    [
      "#010203",
      "#010203"
    ]
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
