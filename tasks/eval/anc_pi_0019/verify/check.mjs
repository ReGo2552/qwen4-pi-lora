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
const {pathToFileURL}=await import("node:url");
const {replay}=await import(pathToFileURL(path.join(root,"editor.mjs")).href);
const initial={name:"Morning",credit:"",tracks:[]};
replay(initial,[{op:"track.add",track:"m",name:"Monitor"}]);
assert.deepEqual(initial,{name:"Morning",credit:"",tracks:[]},"initial input is preserved");
const samples=[
  [
    "nested snapshots",
    [],
    {
      "initial": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "actions": [
        {
          "op": "cue.label",
          "track": "music",
          "cue": "a",
          "value": "Door opens"
        },
        {
          "op": "tag.add",
          "track": "music",
          "tag": "rain"
        },
        {
          "op": "undo"
        },
        {
          "op": "undo"
        }
      ]
    },
    {
      "state": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "undo": 0,
      "redo": 2
    }
  ],
  [
    "redo after ineffective edits",
    [],
    {
      "initial": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "actions": [
        {
          "op": "track.gain",
          "track": "music",
          "value": 0.5
        },
        {
          "op": "undo"
        },
        {
          "op": "track.name",
          "track": "music",
          "value": "House mix"
        },
        {
          "op": "tag.remove",
          "track": "music",
          "tag": "not here"
        },
        {
          "op": "redo"
        }
      ]
    },
    {
      "state": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 0.5,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "undo": 1,
      "redo": 0
    }
  ],
  [
    "redo branches only on change",
    [],
    {
      "initial": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "actions": [
        {
          "op": "track.drop",
          "track": "room"
        },
        {
          "op": "undo"
        },
        {
          "op": "cue.label",
          "track": "music",
          "cue": "a",
          "value": "Door opens"
        },
        {
          "op": "redo"
        }
      ]
    },
    {
      "state": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Door opens",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "undo": 1,
      "redo": 0
    }
  ],
  [
    "unavailable commands",
    [],
    {
      "initial": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "actions": [
        {
          "op": "undo"
        },
        {
          "op": "redo"
        },
        {
          "op": "unknown"
        }
      ]
    },
    {
      "state": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "undo": 0,
      "redo": 0
    }
  ],
  [
    "structural edits undo",
    [],
    {
      "initial": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "actions": [
        {
          "op": "cue.transfer",
          "track": "music",
          "cue": "b",
          "toTrack": "room"
        },
        {
          "op": "track.duplicate",
          "track": "music",
          "as": "side"
        },
        {
          "op": "undo"
        },
        {
          "op": "undo"
        },
        {
          "op": "redo"
        },
        {
          "op": "undo"
        }
      ]
    },
    {
      "state": {
        "name": "Summer set",
        "credit": "Local studio",
        "tracks": [
          {
            "id": "music",
            "name": "House mix",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [
              "evening"
            ],
            "cues": [
              {
                "id": "a",
                "label": "Entrance",
                "at": 40,
                "length": 0,
                "enabled": true,
                "notes": ""
              },
              {
                "id": "b",
                "label": "Blackout",
                "at": 800,
                "length": 0,
                "enabled": true,
                "notes": ""
              }
            ]
          },
          {
            "id": "room",
            "name": "Stage",
            "muted": false,
            "solo": false,
            "gain": 1,
            "tags": [],
            "cues": []
          }
        ]
      },
      "undo": 0,
      "redo": 2
    }
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}

const at={id:"e",label:"Entry",at:400,length:2,enabled:true,notes:""};
const tr={id:"one",name:"Mic",muted:false,solo:false,gain:1,tags:[],cues:[at]};
const original={name:"Live",credit:"",tracks:[tr]};
for(const action of [
 {op:"track.muted",track:"one",value:true},
 {op:"cue.length",track:"one",cue:"e",value:12},
 {op:"track.duplicate",track:"one",as:"two"}
]){
 const one=replay(original,[action]);
 assert.equal(one.undo,1);
 assert.deepEqual(replay(original,[action,{op:"undo"}]),{state:original,undo:0,redo:1});
 assert.deepEqual(replay(original,[action,{op:"undo"},{op:"redo"}]),one);
}
