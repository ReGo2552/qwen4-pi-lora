// Command book for the rack workbench. Used by the CLI and the batch importer.
// Extension point for the format-specific rule.
import { evaluate, listCommands, sampleFor, describeCommand } from './protocol.mjs';

// Shift note numbers by semitones, excluding values outside the keyboard range.
function command1(input) {
  const {keys,shift,low,high}=input;
  return keys.map(k=>k+shift).filter(k=>k>=low && k<=high);
}

// Sum mono tracks in sample order; shorter tracks contribute zero after their end.
function command2(input) {
  const out=[];
  for (const lane of input.tracks) {
    lane.forEach((value,i)=>{out[i]=(out[i]||0)+value;});
  }
  return out;
}

// Mirror cue positions within the discrete interval [0,length).
function command3(input) {
  return input.cues.filter(x=>x>=0 && x<input.length)
    .map(x=>input.length-1-x)
    .sort((a,b)=>a-b);
}

// Emit the initial gate state followed only by transitions across a level.
function command4(input) {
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
function command5(input) {
  const {sample,left,right}=input;
  return [Math.round(sample*left/100), Math.round(sample*right/100)];
}

// Concatenate sections but retain their starting offsets in sample units.
function command6(input) {
  const samples=[],starts=[];
  for (const section of input.sections) {
    starts.push(samples.length);
    samples.push(...section);
  }
  return {samples,starts};
}

export function run({left,right,index,steps}) {
  const answer=[];
  for (let i=0; i<left.length; i++) {
    answer.push(Math.round(left[i]*(steps-index)/steps) + Math.round(right[i]*index/steps));
  }
  return answer;
}

// Find the first sample with greatest absolute magnitude.
function command7(input) {
  let index=null,maximum=-1;
  input.samples.forEach((v,i)=>{
    if (Math.abs(v)>maximum) {index=i;maximum=Math.abs(v);}
  });
  return index;
}

// Suppress adjacent repeated automation values, keeping each first timestamp.
function command8(input) {
  const result=[];
  for (const item of input.changes) {
    if (!result.length || result.at(-1)[1]!==item[1]) result.push(item);
  }
  return result;
}

const book = Object.freeze({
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
    apply: command1,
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
    apply: command2,
  },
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
    apply: command3,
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
    apply: command4,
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
    apply: command5,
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
    apply: command6,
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
    apply: command7,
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
    apply: command8,
  },
  "lamp-fade": {
    title: "Lamp Fade",
    fields: ["left","right","index","steps"],
    example: {"left":[1],"right":[1],"index":1,"steps":2},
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
