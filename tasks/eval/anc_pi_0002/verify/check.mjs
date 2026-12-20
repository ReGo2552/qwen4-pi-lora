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
    "2026-01-01",
    [],
    {
      "date": "2026-01-01"
    },
    {
      "date": "2026-01-01",
      "hours": null,
      "reason": "New year closure"
    }
  ],
  [
    "2026-03-14",
    [],
    {
      "date": "2026-03-14"
    },
    {
      "date": "2026-03-14",
      "hours": null,
      "reason": "Collection review"
    }
  ],
  [
    "2026-02-06",
    [],
    {
      "date": "2026-02-06"
    },
    {
      "date": "2026-02-06",
      "hours": "13:00–21:00",
      "reason": "Late gallery evening"
    }
  ],
  [
    "2028-07-11",
    [],
    {
      "date": "2028-07-11"
    },
    {
      "date": "2028-07-11",
      "hours": null,
      "reason": "Conservation"
    }
  ],
  [
    "2026-02-08",
    [],
    {
      "date": "2026-02-08"
    },
    {
      "date": "2026-02-08",
      "hours": "10:00–16:00",
      "reason": "Weekly timetable"
    }
  ],
  [
    "2026-02-09",
    [],
    {
      "date": "2026-02-09"
    },
    {
      "date": "2026-02-09",
      "hours": null,
      "reason": "Weekly timetable"
    }
  ],
  [
    "2027-12-31",
    [],
    {
      "date": "2027-12-31"
    },
    {
      "date": "2027-12-31",
      "hours": null,
      "reason": "Year-end closure"
    }
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
