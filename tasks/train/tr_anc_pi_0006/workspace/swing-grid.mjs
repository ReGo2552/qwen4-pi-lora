// Command book for the rack workbench. Used by the CLI and the batch importer.
import { evaluate, listCommands, sampleFor, describeCommand } from './protocol.mjs';

// Mirror cue positions within the discrete interval [0,length).
function command1(input) {
  return input.cues.filter(x=>x>=0 && x<input.length)
    .map(x=>input.length-1-x)
    .sort((a,b)=>a-b);
}

// Emit the initial gate state followed only by transitions across a level.
function command2(input) {
  const out=[];
  let last;
  for (const [index,value] of input.values.entries()) {
    const high = value>=input.limit;
    if (high!==last) out.push([index,high]);
    last=high;
  }
  return out;
}

// Apply integer left/right gains without dropping a silent channel.
function command3(input) {
  const {sample,left,right}=input;
  return [Math.round(sample*left/100), Math.round(sample*right/100)];
}

// Concatenate sections but retain their starting offsets in sample units.
function command4(input) {
  const samples=[],starts=[];
  for (const section of input.sections) {
    starts.push(samples.length);
    samples.push(...section);
  }
  return {samples,starts};
}

// Find the first sample with greatest absolute magnitude.
function command5(input) {
  let index=null,maximum=-1;
  input.samples.forEach((v,i)=>{
    if (Math.abs(v)>maximum) {index=i;maximum=Math.abs(v);}
  });
  return index;
}

// Suppress adjacent repeated automation values, keeping each first timestamp.
function command6(input) {
  const result=[];
  for (const item of input.changes) {
    if (!result.length || result.at(-1)[1]!==item[1]) result.push(item);
  }
  return result;
}

export function run({tick,unit,delay}) {
  const length = 2 * unit;
  const start = Math.trunc(tick / length) * length;
  if (tick === start) return start;
  return start + delay;
}

// Shift note numbers by semitones, excluding values outside the keyboard range.
function command7(input) {
  const {keys,shift,low,high}=input;
  return keys.map(k=>k+shift).filter(k=>k>=low && k<=high);
}

// Sum mono tracks in sample order; shorter tracks contribute zero after their end.
function command8(input) {
  const out=[];
  for (const lane of input.tracks) {
    lane.forEach((value,i)=>{out[i]=(out[i]||0)+value;});
  }
  return out;
}

const book = Object.freeze({
  "track.backward": {
    title: "Mirror cue positions within the discrete interval [0,length).",
    fields: [
      "length",
      "cues",
    ],
    example: {
      "length": 9,
      "cues": [
        1,
        4,
        7
      ]
    },
    apply: command1,
  },
  "lane.threshold": {
    title: "Emit the initial gate state followed only by transitions across a level.",
    fields: [
      "values",
      "limit",
    ],
    example: {
      "values": [
        2,
        4,
        5,
        0
      ],
      "limit": 4
    },
    apply: command2,
  },
  "audio.pan": {
    title: "Apply integer left/right gains without dropping a silent channel.",
    fields: [
      "sample",
      "left",
      "right",
    ],
    example: {
      "sample": 20,
      "left": 0,
      "right": 80
    },
    apply: command3,
  },
  "track.flatten": {
    title: "Concatenate sections but retain their starting offsets in sample units.",
    fields: [
      "sections",
    ],
    example: {
      "sections": [
        [
          1,
          2
        ],
        [],
        [
          4
        ]
      ]
    },
    apply: command4,
  },
  "track.peak": {
    title: "Find the first sample with greatest absolute magnitude.",
    fields: [
      "samples",
    ],
    example: {
      "samples": [
        -4,
        4,
        2
      ]
    },
    apply: command5,
  },
  "lane.thin": {
    title: "Suppress adjacent repeated automation values, keeping each first timestamp.",
    fields: [
      "changes",
    ],
    example: {
      "changes": [
        [
          0,
          2
        ],
        [
          4,
          2
        ],
        [
          6,
          0
        ],
        [
          8,
          2
        ]
      ]
    },
    apply: command6,
  },
  "note.transpose": {
    title: "Shift note numbers by semitones, excluding values outside the keyboard range.",
    fields: [
      "keys",
      "shift",
      "low",
      "high",
    ],
    example: {
      "keys": [
        46,
        48,
        54
      ],
      "shift": 2,
      "low": 48,
      "high": 55
    },
    apply: command7,
  },
  "audio.mix": {
    title: "Sum mono tracks in sample order; shorter tracks contribute zero after their end.",
    fields: [
      "tracks",
    ],
    example: {
      "tracks": [
        [
          2,
          1
        ],
        [
          1
        ],
        [
          0,
          2,
          4
        ]
      ]
    },
    apply: command8,
  },
  "swing-grid": {
    title: "Swing Grid",
    fields: ["tick","unit","delay"],
    example: {"tick":-4,"unit":4,"delay":6},
    apply: run,
  },
});

export function names() {
  return listCommands(book);
}

export function help(name) {
  return describeCommand(book, name);
}

export function sample(name) {
  return sampleFor(book, name);
}

export function apply(name, input) {
  return evaluate(book, name, input);
}
