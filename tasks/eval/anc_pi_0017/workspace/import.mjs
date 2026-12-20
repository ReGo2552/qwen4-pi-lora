// Sheet formats and the paired theatre import/export interface. No packages required.
const profiles={
  "cast": {
    "delimiter": ";",
    "label": "Cast callers",
    "columns": [
      "scene",
      "performer",
      "stand-in",
      "notes"
    ],
    "help": "Calls have a leading scene identifier."
  },
  "wardrobe": {
    "delimiter": ",",
    "label": "Wardrobe labels",
    "columns": [
      "rack",
      "piece",
      "wearer",
      "notes"
    ],
    "help": "Return the rack to the wardrobe coordinator."
  },
  "lights": {
    "delimiter": "\t",
    "label": "Lighting plot",
    "columns": [
      "cue",
      "circuit",
      "position",
      "color"
    ],
    "help": "The cue identifier is shared with the run sheet."
  },
  "music": {
    "delimiter": ",",
    "label": "Orchestra book",
    "columns": [
      "number",
      "title",
      "lead",
      "bar"
    ],
    "help": "Bar numbers are printed on conductor copies."
  },
  "props": {
    "delimiter": ";",
    "label": "Prop checkout",
    "columns": [
      "tag",
      "item",
      "borrower",
      "return"
    ],
    "help": "Returns are entered after the evening performance."
  },
  "rooms": {
    "delimiter": "\t",
    "label": "Rehearsal bookings",
    "columns": [
      "day",
      "room",
      "group",
      "time"
    ],
    "help": "Room bookings use local wall time."
  },
  "travel": {
    "delimiter": ",",
    "label": "Travel roster",
    "columns": [
      "day",
      "person",
      "origin",
      "arrival"
    ],
    "help": "Record city names as printed."
  },
  "volunteers": {
    "delimiter": ",",
    "label": "Front desk shifts",
    "columns": [
      "role",
      "member",
      "starts",
      "desk"
    ],
    "help": "The desk ID follows the duty rota."
  },
  "program": {
    "delimiter": ";",
    "label": "Programme headings",
    "columns": [
      "section",
      "title",
      "credit",
      "page"
    ],
    "help": "Keep accents in the title."
  },
  "subtitles": {
    "delimiter": "\t",
    "label": "Surtitles",
    "columns": [
      "id",
      "scene",
      "line",
      "locale"
    ],
    "help": "Keep a subtitle line as a single cell."
  },
  "media": {
    "delimiter": ",",
    "label": "Projection media",
    "columns": [
      "id",
      "asset",
      "surface",
      "scene"
    ],
    "help": "Media paths are relative to the project."
  },
  "voices": {
    "delimiter": ";",
    "label": "Voice sessions",
    "columns": [
      "actor",
      "line",
      "take",
      "quality"
    ],
    "help": "One actor can record several takes."
  },
  "seating": {
    "delimiter": ",",
    "label": "Seats on hold",
    "columns": [
      "row",
      "seat",
      "holder",
      "reason"
    ],
    "help": "The holder may be a school or group."
  },
  "workshop": {
    "delimiter": "\t",
    "label": "Workshop cut list",
    "columns": [
      "stock",
      "length",
      "unit",
      "task"
    ],
    "help": "Do not mix physical units."
  },
  "posters": {
    "delimiter": ";",
    "label": "Poster delivery",
    "columns": [
      "venue",
      "size",
      "count",
      "contact"
    ],
    "help": "Sizes follow the print order."
  },
  "calls": {
    "delimiter": ",",
    "label": "Daily calls",
    "columns": [
      "performer",
      "time",
      "room",
      "scene"
    ],
    "help": "Calls may change after a rehearsal."
  },
  "signage": {
    "delimiter": "\t",
    "label": "Signs in use",
    "columns": [
      "location",
      "language",
      "text",
      "owner"
    ],
    "help": "The printed sign text is supplied by the venue."
  },
  "credits": {
    "delimiter": ",",
    "label": "Billing credits",
    "columns": [
      "role",
      "display",
      "order",
      "approval"
    ],
    "help": "Credit order is chosen by production."
  },
  "tours": {
    "delimiter": ";",
    "label": "Tour stops",
    "columns": [
      "city",
      "venue",
      "opens",
      "closes"
    ],
    "help": "Each touring date has one local venue."
  },
  "inventory": {
    "delimiter": "\t",
    "label": "Warehouse transfer",
    "columns": [
      "item",
      "from",
      "to",
      "quantity"
    ],
    "help": "Keep item identifiers unchanged."
  },
  "programme": {
    "delimiter": ",",
    "label": "Printed booklet",
    "columns": [
      "page",
      "heading",
      "body",
      "editor"
    ],
    "help": "Text may contain quoted dialogue."
  },
  "transport": {
    "delimiter": ";",
    "label": "Vehicle loads",
    "columns": [
      "van",
      "item",
      "count",
      "stop"
    ],
    "help": "A van may serve more than one stop."
  },
  "auditions": {
    "delimiter": "\t",
    "label": "Audition slots",
    "columns": [
      "time",
      "name",
      "piece",
      "panel"
    ],
    "help": "Panel names may contain punctuation."
  },
  "scenes": {
    "delimiter": ",",
    "label": "Scene breakdown",
    "columns": [
      "act",
      "number",
      "location",
      "action"
    ],
    "help": "Locations can contain commas."
  },
  "fittings": {
    "delimiter": ";",
    "label": "Costume fittings",
    "columns": [
      "performer",
      "room",
      "date",
      "notes"
    ],
    "help": "On-the-day corrections stay in notes."
  },
  "hospitality": {
    "delimiter": "\t",
    "label": "Hospitality room",
    "columns": [
      "artist",
      "arrival",
      "request",
      "contact"
    ],
    "help": "Keep dietary requests verbatim."
  },
  "floorplan": {
    "delimiter": ",",
    "label": "Floor marks",
    "columns": [
      "mark",
      "x",
      "y",
      "surface"
    ],
    "help": "Coordinates refer to the current stage drawing."
  },
  "sound": {
    "delimiter": ";",
    "label": "Sound cue sheet",
    "columns": [
      "cue",
      "asset",
      "fade",
      "level"
    ],
    "help": "Do not round user-entered fade lengths."
  },
  "captions": {
    "delimiter": "\t",
    "label": "Caption preview",
    "columns": [
      "time",
      "speaker",
      "line",
      "colour"
    ],
    "help": "Display text may span multiple screen rows."
  },
  "library": {
    "delimiter": ",",
    "label": "Music library",
    "columns": [
      "shelf",
      "title",
      "arranger",
      "edition"
    ],
    "help": "Do not update published titles during import."
  }
};

function fields(text,sep){
 const clean=text.replace(/\r\n/g,"\n");
 if(clean==="")return [];
 const lines=clean.split("\n");
 if(lines[lines.length-1]==="")lines.pop();
 return lines.map(line=>line.split(sep));
}

export function readSheet(text,profile) {
 const dialect=profiles[profile];
 if(!dialect)throw new RangeError("unknown theatre import profile: "+profile);
 return fields(text,dialect.delimiter);
}
export function writeSheet(rows,profile) {
 const dialect=profiles[profile];
 if(!dialect)throw new RangeError("unknown theatre export profile: "+profile);
 const sep=dialect.delimiter;
 const encode=val=>{
   const text=String(val);
   return text.includes('"') || text.includes(sep) || /[\r\n]/.test(text)
     ? '"'+text.replaceAll('"','""')+'"' : text;
 };
 return rows.map(row=>row.map(encode).join(sep)).join("\n");
}
export function describe(profile) {
 const d=profiles[profile];
 return d ? {label:d.label,columns:d.columns,help:d.help} : null;
}
