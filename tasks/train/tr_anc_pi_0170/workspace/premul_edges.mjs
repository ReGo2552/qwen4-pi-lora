import { readFile } from "node:fs/promises";
import { createInterface } from "node:readline";
import { pathToFileURL } from "node:url";
import { prepare } from "./reflect_coordinates.mjs";
import { calculate } from "./premul_filter.mjs";

export function runRecord(record) {
  return calculate(prepare(record));
}

export async function* results(lines) {
  let physicalLine = 0;
  for await (const line of lines) {
    physicalLine += 1;
    if (!line.trim()) continue;
    try {
      yield runRecord(JSON.parse(line));
    } catch (error) {
      throw new Error("record " + physicalLine + ": " + error.message);
    }
  }
}

async function cli(args) {
  const [mode = "--records", source] = args;
  if (mode === "--catalog") {
    const rows = JSON.parse(await readFile(source, "utf8"));
    for (const row of rows) console.log(JSON.stringify(runRecord(row.input)));
    return;
  }
  if (!["--records", "--collect"].includes(mode))
    throw new Error("expected --records, --collect or --catalog PATH");
  const reader = createInterface({input: process.stdin, crlfDelay: Infinity});
  const all = [];
  for await (const item of results(reader)) {
    if (mode === "--collect") all.push(item);
    else console.log(JSON.stringify(item));
  }
  if (mode === "--collect") console.log(JSON.stringify(all));
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  cli(process.argv.slice(2)).catch(error => {
    console.error(error.message);
    process.exitCode = 2;
  });
}
