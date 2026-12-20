import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "credits.sh"];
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
    "missing middle",
    [],
    {
      "pieces": [
        {
          "slug": "clouds",
          "credits": [
            {
              "who": "ed-01",
              "role": "copy"
            },
            {
              "who": "not-in-directory",
              "role": "illustration"
            },
            {
              "who": "ed-01",
              "role": "revision"
            }
          ]
        }
      ]
    },
    [
      {
        "slug": "clouds",
        "byline": [
          {
            "name": "Anya Field",
            "role": "copy"
          },
          {
            "name": null,
            "role": "illustration"
          },
          {
            "name": "Anya Field",
            "role": "revision"
          }
        ]
      }
    ]
  ],
  [
    "empty and duplicates",
    [],
    {
      "pieces": [
        {
          "slug": "note",
          "credits": []
        },
        {
          "slug": "feature",
          "credits": [
            {
              "who": "x",
              "role": "edit"
            },
            {
              "who": "x",
              "role": "edit"
            }
          ]
        }
      ],
      "people": []
    },
    [
      {
        "slug": "note",
        "byline": []
      },
      {
        "slug": "feature",
        "byline": [
          {
            "name": null,
            "role": "edit"
          },
          {
            "name": null,
            "role": "edit"
          }
        ]
      }
    ]
  ],
  [
    "custom directory",
    [],
    {
      "people": [
        {
          "id": "a",
          "display": "A"
        },
        {
          "id": "ed-01",
          "display": "Local name"
        }
      ],
      "pieces": [
        {
          "slug": "cover",
          "credits": [
            {
              "who": "ed-01",
              "role": "camera"
            },
            {
              "who": "a",
              "role": "text"
            }
          ]
        }
      ]
    },
    [
      {
        "slug": "cover",
        "byline": [
          {
            "name": "Local name",
            "role": "camera"
          },
          {
            "name": "A",
            "role": "text"
          }
        ]
      }
    ]
  ],
  [
    "empty issue",
    [],
    {
      "pieces": []
    },
    []
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
