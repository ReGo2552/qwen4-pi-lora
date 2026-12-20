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
    "diamond",
    [],
    {
      "graph": {
        "a": {
          "needs": []
        },
        "b": {
          "needs": [
            "a"
          ]
        },
        "c": {
          "needs": [
            "b"
          ]
        },
        "d": {
          "needs": [
            "b",
            "b"
          ]
        },
        "e": {
          "needs": [
            "c",
            "d"
          ]
        }
      },
      "targets": [
        "e",
        "c",
        "e"
      ]
    },
    {
      "steps": [
        "a",
        "b",
        "c",
        "d",
        "e"
      ],
      "error": null
    }
  ],
  [
    "structured cycle",
    [],
    {
      "graph": {
        "ok": {
          "needs": []
        },
        "a": {
          "needs": [
            "b"
          ]
        },
        "b": {
          "needs": [
            "a"
          ]
        }
      },
      "targets": [
        "ok",
        "a"
      ]
    },
    {
      "steps": [],
      "error": "cycle:a"
    }
  ],
  [
    "unknown dependency",
    [],
    {
      "graph": {
        "l": {
          "needs": []
        },
        "m": {
          "needs": [
            "l"
          ]
        },
        "n": {
          "needs": [
            "m",
            "absent"
          ]
        }
      },
      "targets": [
        "m",
        "n"
      ]
    },
    {
      "steps": [],
      "error": "unknown:absent"
    }
  ],
  [
    "stable independent targets",
    [],
    {
      "graph": {
        "z": {
          "needs": []
        },
        "a": {
          "needs": []
        },
        "b": {
          "needs": [
            "z",
            "a"
          ]
        },
        "n": {
          "needs": []
        }
      },
      "targets": [
        "n",
        "b"
      ]
    },
    {
      "steps": [
        "n",
        "z",
        "a",
        "b"
      ],
      "error": null
    }
  ],
  [
    "empty custom graph",
    [],
    {
      "graph": {},
      "targets": [
        "release"
      ]
    },
    {
      "steps": [],
      "error": "unknown:release"
    }
  ],
  [
    "no requested tasks",
    [],
    {
      "graph": {},
      "targets": []
    },
    {
      "steps": [],
      "error": null
    }
  ],
  [
    "editorial workflow",
    [],
    {
      "targets": [
        "audio.4",
        "audio.2",
        "release"
      ]
    },
    {
      "steps": [
        "issue",
        "sources",
        "style",
        "audio.1",
        "audio.2",
        "audio.3",
        "audio.4",
        "audio.5",
        "photo.1",
        "photo.2",
        "photo.3",
        "photo.4",
        "photo.5",
        "copy.1",
        "copy.2",
        "copy.3",
        "copy.4",
        "copy.5",
        "art.1",
        "art.2",
        "art.3",
        "art.4",
        "art.5",
        "layout.1",
        "layout.2",
        "layout.3",
        "layout.4",
        "layout.5",
        "web.1",
        "web.2",
        "web.3",
        "web.4",
        "web.5",
        "press.1",
        "press.2",
        "press.3",
        "press.4",
        "press.5",
        "archive.1",
        "archive.2",
        "archive.3",
        "archive.4",
        "archive.5",
        "release"
      ],
      "error": null
    }
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
