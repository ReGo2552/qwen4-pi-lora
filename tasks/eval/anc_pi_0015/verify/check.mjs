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
    "marker example",
    [],
    {
      "text": "Mention <!-- stock:begin --> without editing.\nIntro\n<!-- stock:begin -->\nold\n<!-- stock:end -->\nnotes\n",
      "items": [
        "pencil",
        "ink"
      ]
    },
    "Mention <!-- stock:begin --> without editing.\nIntro\n<!-- stock:begin -->\n- pencil\n- ink\n<!-- stock:end -->\nnotes\n"
  ],
  [
    "CRLF",
    [],
    {
      "text": "a\r\n<!-- stock:begin -->\r\nwas\r\n<!-- stock:end -->\r\nz\r\n",
      "items": [
        "A"
      ]
    },
    "a\r\n<!-- stock:begin -->\r\n- A\r\n<!-- stock:end -->\r\nz\r\n"
  ],
  [
    "missing marker",
    [],
    {
      "text": "mention <!-- stock:begin --> here\n<!-- stock:end -->\n",
      "items": [
        "x"
      ]
    },
    "mention <!-- stock:begin --> here\n<!-- stock:end -->\n"
  ],
  [
    "no trailing newline",
    [],
    {
      "text": "<!-- stock:begin -->\nunused\n<!-- stock:end -->",
      "items": []
    },
    "<!-- stock:begin -->\n<!-- stock:end -->"
  ],
  [
    "embedded closing marker",
    [],
    {
      "text": "<!-- stock:begin -->\nnote <!-- stock:end --> x\n<!-- stock:end -->\nFinish",
      "items": [
        "later"
      ]
    },
    "<!-- stock:begin -->\n- later\n<!-- stock:end -->\nFinish"
  ],
  [
    "default handbook",
    [],
    {
      "items": [
        "A4 cards",
        "Envelope"
      ]
    },
    "# Studio store handbook\n\nExamples of markers such as <!-- stock:begin --> belong to the written guide; keep this line.\n\n## Delivery check\n\nOwner: desk 1.\nCheck the delivery check sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Unpacking\n\nOwner: desk 2.\nCheck the unpacking sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Labels\n\nOwner: desk 3.\nCheck the labels sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Shelving\n\nOwner: desk 4.\nCheck the shelving sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Reprint request\n\nOwner: desk 1.\nCheck the reprint request sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Week close\n\nOwner: desk 2.\nCheck the week close sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Exchange desk\n\nOwner: desk 3.\nCheck the exchange desk sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n<!-- stock:begin -->\n- A4 cards\n- Envelope\n<!-- stock:end -->\n\n## Shelf marks\n\nOwner: desk 4.\nCheck the shelf marks sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Storage notes\n\nOwner: desk 1.\nCheck the storage notes sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Volunteer rota\n\nOwner: desk 2.\nCheck the volunteer rota sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Photo records\n\nOwner: desk 3.\nCheck the photo records sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Room handoff\n\nOwner: desk 4.\nCheck the room handoff sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Loan desk\n\nOwner: desk 1.\nCheck the loan desk sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Catalogue\n\nOwner: desk 2.\nCheck the catalogue sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n\n## Restoration\n\nOwner: desk 3.\nCheck the restoration sheet before logging changes.\n- Record the shift number.\n- Note any mismatch.\n- Sign at handoff.\n"
  ]
];
for(const [label, args, stdin, expected, kind="json"] of samples) {
 const out=run(args,typeof stdin==="string" ? stdin : JSON.stringify(stdin));
 if(kind==="text")assert.equal(out,expected,label);
 else assert.deepEqual(JSON.parse(out),expected,label);
}
