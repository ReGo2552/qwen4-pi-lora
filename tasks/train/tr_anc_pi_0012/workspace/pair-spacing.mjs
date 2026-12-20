// Command book for the plate workbench. Used by the CLI and the batch importer.
// Extension point for the format-specific rule.
import { evaluate, listCommands, sampleFor, describeCommand } from './protocol.mjs';

// Bound a set of two-dimensional vertices; empty geometry has no extent.
function command1(input) {
  if (!input.points.length) return null;
  let [x0,y0]=input.points[0], x1=x0,y1=y0;
  for (const [x,y] of input.points) {
    x0=Math.min(x0,x); x1=Math.max(x1,x);
    y0=Math.min(y0,y); y1=Math.max(y1,y);
  }
  return [x0,y0,x1,y1];
}

// Return all letterpress colours actually used, from highest to lowest coverage.
function command2(input) {
  const count=new Map();
  for (const [colour,amount] of input.layers) {
    if (amount>0) count.set(colour,(count.get(colour)||0)+amount);
  }
  return [...count].sort((a,b)=>b[1]-a[1] || (a[0]<b[0]?-1:1));
}

// Plan uninterrupted runs of sheets with the same stock code.
function command3(input) {
  const out=[];
  for (const stock of input.stocks) {
    const prev=out.at(-1);
    if (prev?.stock===stock) prev.count++;
    else out.push({stock,count:1});
  }
  return out;
}

// Report the channels changed between two arrays; retain their physical order.
function command4(input) {
  const {before,after}=input;
  return before.flatMap((v,i)=>v===after[i]?[]:[{index:i,from:v,to:after[i]}]);
}

// Convert a page from integer millimetres to printer dots at the requested dpi.
function command5(input) {
  const {size,dpi} = input;
  return size.map(mm=>Math.round(mm*dpi/25.4));
}

export function run({text,pairs,widths,fallback}) {
  let x=0, previous=null;
  const origins=[];
  for (const char of text) {
    if (char==='\n') { x=0; previous=null; origins.push(null); continue; }
    if (previous!==null) x += pairs[char+previous] ?? 0;
    origins.push(x);
    x += widths[char] ?? fallback;
    previous=char;
  }
  return origins;
}

// Subtract the horizontal and vertical margins independently; never emit a negative extent.
function command6(input) {
  const [w,h]=input.size;
  const [l,t,r,b]=input.margins;
  return [Math.max(0,w-l-r),Math.max(0,h-t-b)];
}

// Select the index of the material band containing a distance from the left cut.
function command7(input) {
  let distance = input.distance;
  if (distance<0) return null;
  for (const [i,width] of input.widths.entries()) {
    if (distance<width) return i;
    distance-=width;
  }
  return null;
}

// Snap Cartesian coordinates to a nonzero grid with an explicit offset.
function command8(input) {
  const {point,origin,spacing}=input;
  return point.map((p,i)=>origin[i]+Math.round((p-origin[i])/spacing)*spacing);
}

const book = Object.freeze({
  "plot.extent": {
    title: "Bound a set of two-dimensional vertices; empty geometry has no extent.",
    fields: [
      "points",
    ],
    example: {
      "points": [
        [
          1,
          8
        ],
        [
          -1,
          4
        ],
        [
          5,
          7
        ]
      ]
    },
    apply: command1,
  },
  "press.ink": {
    title: "Return all letterpress colours actually used, from highest to lowest coverage.",
    fields: [
      "layers",
    ],
    example: {
      "layers": [
        [
          "red",
          2
        ],
        [
          "teal",
          7
        ],
        [
          "red",
          2
        ]
      ]
    },
    apply: command2,
  },
  "paper.stacks": {
    title: "Plan uninterrupted runs of sheets with the same stock code.",
    fields: [
      "stocks",
    ],
    example: {
      "stocks": [
        "rag",
        "rag",
        "linen",
        "rag"
      ]
    },
    apply: command3,
  },
  "press.tint": {
    title: "Report the channels changed between two arrays; retain their physical order.",
    fields: [
      "before",
      "after",
    ],
    example: {
      "before": [
        0,
        9,
        0,
        9
      ],
      "after": [
        0,
        1,
        0,
        4
      ]
    },
    apply: command4,
  },
  "paper.mm": {
    title: "Convert a page from integer millimetres to printer dots at the requested dpi.",
    fields: [
      "size",
      "dpi",
    ],
    example: {
      "size": [
        254,
        127
      ],
      "dpi": 100
    },
    apply: command5,
  },
  "paper.inset": {
    title: "Subtract the horizontal and vertical margins independently; never emit a negative extent.",
    fields: [
      "size",
      "margins",
    ],
    example: {
      "size": [
        12,
        7
      ],
      "margins": [
        2,
        1,
        3,
        4
      ]
    },
    apply: command6,
  },
  "tile.band": {
    title: "Select the index of the material band containing a distance from the left cut.",
    fields: [
      "widths",
      "distance",
    ],
    example: {
      "widths": [
        2,
        5,
        1
      ],
      "distance": 2
    },
    apply: command7,
  },
  "plot.snap": {
    title: "Snap Cartesian coordinates to a nonzero grid with an explicit offset.",
    fields: [
      "point",
      "origin",
      "spacing",
    ],
    example: {
      "point": [
        12,
        9
      ],
      "origin": [
        2,
        1
      ],
      "spacing": 4
    },
    apply: command8,
  },
  "pair-spacing": {
    title: "Pair Spacing",
    fields: ["text","pairs","widths","fallback"],
    example: {"text":"AV","pairs":{"AV":-2},"widths":{"A":5,"V":5},"fallback":6},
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
