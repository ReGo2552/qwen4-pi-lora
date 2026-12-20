// Command book for the tables workbench. Used by the CLI and the batch importer.
import { evaluate, listCommands, sampleFor, describeCommand } from './protocol.mjs';

export function run({moves}) {
  let x=0, y=0;
  const seen = new Set(['0,0']);
  const vectors = {R:[1,0], L:[-1,0], U:[0,1], D:[0,-1]};
  for (const [direction,length] of moves) {
    const [dx,dy] = vectors[direction];
    for (let k=0; k<length; k++) {
      x += dx; y += dy;
      const key = x + ',' + y;
      if (seen.has(key) && k === length-1) return [x,y];
      seen.add(key);
    }
  }
  return null;
}

// List available squares from a rook until the first occupied square, exclusive.
function command1(input) {
  const blocked=new Set(input.occupied),out=[];
  for (const d of [-1,1]) {
    for (let x=input.start+d;x>=0 && x<input.length && !blocked.has(x);x+=d) out.push(x);
  }
  return out;
}

// Preserve roster order while listing every player sharing the highest score.
function command2(input) {
  if (!input.scores.length) return [];
  const max=Math.max(...input.scores.map(s=>s[1]));
  return input.scores.filter(s=>s[1]===max).map(s=>s[0]);
}

// Deal from the top of a stack into a fixed number of player hands.
function command3(input) {
  const hands=Array.from({length:input.players},()=>[]);
  for (const [i,card] of input.deck.entries()) hands[i%hands.length].push(card);
  return hands;
}

// Turn cumulative scores into per-round point changes.
function command4(input) {
  let previous=0;
  return input.totals.map(n=>{
    const difference=n-previous;
    previous=n;
    return difference;
  });
}

// Rotate a physical stack after cutting immediately before a named card.
function command5(input) {
  const i=input.stack.indexOf(input.first);
  if (i<0) return [...input.stack];
  return [...input.stack.slice(i),...input.stack.slice(0,i)];
}

// Exchange an integer amount using descending chip denominations, reporting remainder.
function command6(input) {
  const used=[];
  let value=input.value;
  for (const coin of input.coins) {
    used.push(Math.floor(value/coin));
    value%=coin;
  }
  return {used,remainder:value};
}

// Advance through a turn list, skipping players whose clocks have expired.
function command7(input) {
  const {seats,current}=input;
  const disabled=new Set(input.expired);
  const start=seats.indexOf(current);
  for (let d=1;d<=seats.length;d++) {
    const next=seats[(start+d)%seats.length];
    if (!disabled.has(next)) return next;
  }
  return null;
}

// Return components missing from a requested set after spending pieces in hand.
function command8(input) {
  const remaining=[...input.hand];
  return input.request.filter(piece=>{
    const i=remaining.indexOf(piece);
    if (i<0) return true;
    remaining.splice(i,1);
    return false;
  });
}

const book = Object.freeze({
  "board.rays": {
    title: "List available squares from a rook until the first occupied square, exclusive.",
    fields: [
      "length",
      "start",
      "occupied",
    ],
    example: {
      "length": 7,
      "start": 2,
      "occupied": [
        0,
        5
      ]
    },
    apply: command1,
  },
  "score.tie": {
    title: "Preserve roster order while listing every player sharing the highest score.",
    fields: [
      "scores",
    ],
    example: {
      "scores": [
        [
          "m",
          4
        ],
        [
          "a",
          2
        ],
        [
          "q",
          4
        ]
      ]
    },
    apply: command2,
  },
  "table.hands": {
    title: "Deal from the top of a stack into a fixed number of player hands.",
    fields: [
      "deck",
      "players",
    ],
    example: {
      "deck": [
        "a",
        "b",
        "c",
        "d"
      ],
      "players": 3
    },
    apply: command3,
  },
  "score.gaps": {
    title: "Turn cumulative scores into per-round point changes.",
    fields: [
      "totals",
    ],
    example: {
      "totals": [
        4,
        7,
        6,
        9
      ]
    },
    apply: command4,
  },
  "table.cut": {
    title: "Rotate a physical stack after cutting immediately before a named card.",
    fields: [
      "stack",
      "first",
    ],
    example: {
      "stack": [
        "red",
        "blue",
        "lime"
      ],
      "first": "blue"
    },
    apply: command5,
  },
  "table.chips": {
    title: "Exchange an integer amount using descending chip denominations, reporting remainder.",
    fields: [
      "value",
      "coins",
    ],
    example: {
      "value": 28,
      "coins": [
        10,
        5,
        2
      ]
    },
    apply: command6,
  },
  "turn.clock": {
    title: "Advance through a turn list, skipping players whose clocks have expired.",
    fields: [
      "seats",
      "expired",
      "current",
    ],
    example: {
      "seats": [
        "A",
        "B",
        "C"
      ],
      "expired": [
        "B"
      ],
      "current": "A"
    },
    apply: command7,
  },
  "table.reserve": {
    title: "Return components missing from a requested set after spending pieces in hand.",
    fields: [
      "request",
      "hand",
    ],
    example: {
      "request": [
        "a",
        "b",
        "a"
      ],
      "hand": [
        "a"
      ]
    },
    apply: command8,
  },
  "chalk-walk": {
    title: "Chalk Walk",
    fields: ["moves"],
    example: {"moves":[["R",3],["U",1],["L",2],["D",3]]},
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
