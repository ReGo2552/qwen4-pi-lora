import assert from "node:assert/strict";
import {spawnSync} from "node:child_process";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
const root=process.cwd();
const cmd=["bash", "resolve.sh"];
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
    {
      "view": "print",
      "patch": {}
    },
    {
      "name": "print",
      "density": "comfortable",
      "palette": {
        "background": "#121e3a",
        "surface": "#2b5891",
        "accent": "#4492e8",
        "muted": "#5dcd3f",
        "border": "#770796",
        "link": "#9041ed",
        "warning": "#a97c44",
        "info": "#c2b69b",
        "error": "#dbf0f2",
        "success": "#f52b49",
        "heading": "#0e65a0",
        "body": "#279ff7",
        "mono": "#40da4e",
        "caption": "#5a14a5",
        "subheading": "#734efc",
        "label": "#8c8953",
        "panelTitle": "#a5c3aa",
        "tooltip": "#befe01",
        "current": "#d83858",
        "selected": "#f172af",
        "line": "#0aad06",
        "grid": "#23e75d",
        "row": "#3d21b4",
        "focus": "#565c0b",
        "pressed": "#6f9662",
        "hover": "#88d0b9",
        "paper": "#a20b10",
        "card": "#bb4567",
        "badge": "#d47fbe",
        "code": "#edba15",
        "positive": "#06f46c",
        "negative": "#202ec3",
        "disabled": "#39691a",
        "active": "#52a371",
        "backdrop": "#6bddc8",
        "shadow": "#85181f",
        "text": "#9e5276",
        "brand": "#b78ccd",
        "footer": "#d0c724",
        "button": "#ea017b",
        "menu": "#033bd2",
        "sidebar": "#1c7629",
        "divider": "#35b080",
        "overlay": "#4eead7",
        "mark": "#68252e",
        "search": "#815f85",
        "match": "#9a99dc",
        "track": "#b3d433",
        "thumb": "#cd0e8a",
        "legend": "#e648e1",
        "tick": "#ff8338",
        "axis": "#18bd8f",
        "series": "#31f7e6",
        "spacer": "#4b323d",
        "banner": "#646c94",
        "chip": "#7da6eb",
        "handle": "#96e142",
        "selector": "#b01b99",
        "sticky": "#c955f0",
        "toolbar": "#e29047",
        "markAlt": "#fbca9e",
        "mask": "#1504f5",
        "help": "#2e3f4c"
      },
      "flags": {
        "guides": false,
        "snap": true,
        "preview": false
      }
    }
  ],
  [
    "1",
    [],
    {
      "view": "stage",
      "patch": {
        "flags": {
          "snap": true,
          "preview": false
        },
        "density": "compact"
      }
    },
    {
      "name": "stage",
      "density": "compact",
      "palette": {
        "background": "#121e3a",
        "surface": "#2b5891",
        "accent": "#4492e8",
        "muted": "#5dcd3f",
        "border": "#770796",
        "link": "#9041ed",
        "warning": "#a97c44",
        "info": "#c2b69b",
        "error": "#dbf0f2",
        "success": "#f52b49",
        "heading": "#0e65a0",
        "body": "#279ff7",
        "mono": "#40da4e",
        "caption": "#5a14a5",
        "subheading": "#734efc",
        "label": "#8c8953",
        "panelTitle": "#a5c3aa",
        "tooltip": "#befe01",
        "current": "#d83858",
        "selected": "#f172af",
        "line": "#0aad06",
        "grid": "#23e75d",
        "row": "#3d21b4",
        "focus": "#565c0b",
        "pressed": "#6f9662",
        "hover": "#88d0b9",
        "paper": "#a20b10",
        "card": "#bb4567",
        "badge": "#d47fbe",
        "code": "#edba15",
        "positive": "#06f46c",
        "negative": "#202ec3",
        "disabled": "#39691a",
        "active": "#52a371",
        "backdrop": "#6bddc8",
        "shadow": "#85181f",
        "text": "#9e5276",
        "brand": "#b78ccd",
        "footer": "#d0c724",
        "button": "#ea017b",
        "menu": "#033bd2",
        "sidebar": "#1c7629",
        "divider": "#35b080",
        "overlay": "#4eead7",
        "mark": "#68252e",
        "search": "#815f85",
        "match": "#9a99dc",
        "track": "#b3d433",
        "thumb": "#cd0e8a",
        "legend": "#e648e1",
        "tick": "#ff8338",
        "axis": "#18bd8f",
        "series": "#31f7e6",
        "spacer": "#4b323d",
        "banner": "#646c94",
        "chip": "#7da6eb",
        "handle": "#96e142",
        "selector": "#b01b99",
        "sticky": "#c955f0",
        "toolbar": "#e29047",
        "markAlt": "#fbca9e",
        "mask": "#1504f5",
        "help": "#2e3f4c"
      },
      "flags": {
        "guides": true,
        "snap": true,
        "preview": false
      }
    }
  ],
  [
    "2",
    [],
    {
      "view": "inspect",
      "patch": {
        "flags": {
          "preview": false
        },
        "palette": {
          "accent": "#eee"
        }
      }
    },
    {
      "name": "inspect",
      "density": "comfortable",
      "palette": {
        "background": "#121e3a",
        "surface": "#2b5891",
        "accent": "#eee",
        "muted": "#5dcd3f",
        "border": "#770796",
        "link": "#9041ed",
        "warning": "#a97c44",
        "info": "#c2b69b",
        "error": "#dbf0f2",
        "success": "#f52b49",
        "heading": "#0e65a0",
        "body": "#279ff7",
        "mono": "#40da4e",
        "caption": "#5a14a5",
        "subheading": "#734efc",
        "label": "#8c8953",
        "panelTitle": "#a5c3aa",
        "tooltip": "#befe01",
        "current": "#d83858",
        "selected": "#f172af",
        "line": "#0aad06",
        "grid": "#23e75d",
        "row": "#3d21b4",
        "focus": "#565c0b",
        "pressed": "#6f9662",
        "hover": "#88d0b9",
        "paper": "#a20b10",
        "card": "#bb4567",
        "badge": "#d47fbe",
        "code": "#edba15",
        "positive": "#06f46c",
        "negative": "#202ec3",
        "disabled": "#39691a",
        "active": "#52a371",
        "backdrop": "#6bddc8",
        "shadow": "#85181f",
        "text": "#9e5276",
        "brand": "#b78ccd",
        "footer": "#d0c724",
        "button": "#ea017b",
        "menu": "#033bd2",
        "sidebar": "#1c7629",
        "divider": "#35b080",
        "overlay": "#4eead7",
        "mark": "#68252e",
        "search": "#815f85",
        "match": "#9a99dc",
        "track": "#b3d433",
        "thumb": "#cd0e8a",
        "legend": "#e648e1",
        "tick": "#ff8338",
        "axis": "#18bd8f",
        "series": "#31f7e6",
        "spacer": "#4b323d",
        "banner": "#646c94",
        "chip": "#7da6eb",
        "handle": "#96e142",
        "selector": "#b01b99",
        "sticky": "#c955f0",
        "toolbar": "#e29047",
        "markAlt": "#fbca9e",
        "mask": "#1504f5",
        "help": "#2e3f4c"
      },
      "flags": {
        "guides": true,
        "snap": true,
        "preview": false
      }
    }
  ],
  [
    "3",
    [],
    {
      "view": "absent",
      "patch": {
        "flags": {
          "autosave": false
        }
      }
    },
    {
      "name": "editor",
      "density": "comfortable",
      "palette": {
        "background": "#121e3a",
        "surface": "#2b5891",
        "accent": "#4492e8",
        "muted": "#5dcd3f",
        "border": "#770796",
        "link": "#9041ed",
        "warning": "#a97c44",
        "info": "#c2b69b",
        "error": "#dbf0f2",
        "success": "#f52b49",
        "heading": "#0e65a0",
        "body": "#279ff7",
        "mono": "#40da4e",
        "caption": "#5a14a5",
        "subheading": "#734efc",
        "label": "#8c8953",
        "panelTitle": "#a5c3aa",
        "tooltip": "#befe01",
        "current": "#d83858",
        "selected": "#f172af",
        "line": "#0aad06",
        "grid": "#23e75d",
        "row": "#3d21b4",
        "focus": "#565c0b",
        "pressed": "#6f9662",
        "hover": "#88d0b9",
        "paper": "#a20b10",
        "card": "#bb4567",
        "badge": "#d47fbe",
        "code": "#edba15",
        "positive": "#06f46c",
        "negative": "#202ec3",
        "disabled": "#39691a",
        "active": "#52a371",
        "backdrop": "#6bddc8",
        "shadow": "#85181f",
        "text": "#9e5276",
        "brand": "#b78ccd",
        "footer": "#d0c724",
        "button": "#ea017b",
        "menu": "#033bd2",
        "sidebar": "#1c7629",
        "divider": "#35b080",
        "overlay": "#4eead7",
        "mark": "#68252e",
        "search": "#815f85",
        "match": "#9a99dc",
        "track": "#b3d433",
        "thumb": "#cd0e8a",
        "legend": "#e648e1",
        "tick": "#ff8338",
        "axis": "#18bd8f",
        "series": "#31f7e6",
        "spacer": "#4b323d",
        "banner": "#646c94",
        "chip": "#7da6eb",
        "handle": "#96e142",
        "selector": "#b01b99",
        "sticky": "#c955f0",
        "toolbar": "#e29047",
        "markAlt": "#fbca9e",
        "mask": "#1504f5",
        "help": "#2e3f4c"
      },
      "flags": {
        "guides": true,
        "snap": true,
        "preview": false,
        "autosave": false
      }
    }
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
