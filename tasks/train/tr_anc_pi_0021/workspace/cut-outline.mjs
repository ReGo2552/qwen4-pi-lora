// Command book for the plate workbench. Used by the CLI and the batch importer.
import { evaluate, listCommands, sampleFor, describeCommand } from './protocol.mjs';

export function run({cells}) {
  let length=0;
  for (let r=0; r<cells.length; r++) {
    for (let c=0; c<cells[r].length; c++) {
      if (!cells[r][c]) continue;
      length+=4;
      if (r>0 && cells[r-1][c]) length--;
      if (c>0 && cells[r][c-1]) length-=2;
    }
  }
  return length;
}

// Return all letterpress colours actually used, from highest to lowest coverage.
function command1(input) {
  const count=new Map();
  for (const [colour,amount] of input.layers) {
    if (amount>0) count.set(colour,(count.get(colour)||0)+amount);
  }
  return [...count].sort((a,b)=>b[1]-a[1] || (a[0]<b[0]?-1:1));
}

// Plan uninterrupted runs of sheets with the same stock code.
function command2(input) {
  const out=[];
  for (const stock of input.stocks) {
    const prev=out.at(-1);
    if (prev?.stock===stock) prev.count++;
    else out.push({stock,count:1});
  }
  return out;
}

// Report the channels changed between two arrays; retain their physical order.
function command3(input) {
  const {before,after}=input;
  return before.flatMap((v,i)=>v===after[i]?[]:[{index:i,from:v,to:after[i]}]);
}

// Convert a page from integer millimetres to printer dots at the requested dpi.
function command4(input) {
  const {size,dpi} = input;
  return size.map(mm=>Math.round(mm*dpi/25.4));
}

// Subtract the horizontal and vertical margins independently; never emit a negative extent.
function command5(input) {
  const [w,h]=input.size;
  const [l,t,r,b]=input.margins;
  return [Math.max(0,w-l-r),Math.max(0,h-t-b)];
}

// Select the index of the material band containing a distance from the left cut.
function command6(input) {
  let distance = input.distance;
  if (distance<0) return null;
  for (const [i,width] of input.widths.entries()) {
    if (distance<width) return i;
    distance-=width;
  }
  return null;
}

// Snap Cartesian coordinates to a nonzero grid with an explicit offset.
function command7(input) {
  const {point,origin,spacing}=input;
  return point.map((p,i)=>origin[i]+Math.round((p-origin[i])/spacing)*spacing);
}

// Bound a set of two-dimensional vertices; empty geometry has no extent.
function command8(input) {
  if (!input.points.length) return null;
  let [x0,y0]=input.points[0], x1=x0,y1=y0;
  for (const [x,y] of input.points) {
    x0=Math.min(x0,x); x1=Math.max(x1,x);
    y0=Math.min(y0,y); y1=Math.max(y1,y);
  }
  return [x0,y0,x1,y1];
}

const book = Object.freeze({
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
    apply: command1,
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
    apply: command2,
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
    apply: command3,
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
    apply: command4,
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
    apply: command5,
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
    apply: command6,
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
    apply: command7,
  },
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
    apply: command8,
  },
  "cut-outline": {
    title: "Cut Outline",
    fields: ["cells"],
    example: {"cells":[[1],[1]]},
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
