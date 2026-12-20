#!/usr/bin/env node
/**
 * replay_plan.mjs — Executes a structured pi 1.9.0 action plan (plan.json)
 * using REAL read / write / edit / bash operations against a workspace directory,
 * producing a grounded, contract-exact trajectory JSON record.
 *
 * Usage:
 *   node replay_plan.mjs --workspace /workspace --task /tmp/task.json \
 *     --plan /tmp/plan.json --contract /tmp/pi_contract.json --out /tmp/trajectory.json
 */
import fs from "node:fs";
import path from "node:path";
import crypto from "node:crypto";
import { spawnSync } from "node:child_process";

const MAX_LINES = 2000;
const MAX_BYTES = 50 * 1024;

function parseArgs(argv) {
  const opts = { workspace: "/workspace", task: "", plan: "", contract: "", out: "" };
  for (let i = 0; i < argv.length; i++) {
    const a = argv[i];
    if (a === "--workspace") opts.workspace = argv[++i] || "";
    else if (a === "--task") opts.task = argv[++i] || "";
    else if (a === "--plan") opts.plan = argv[++i] || "";
    else if (a === "--contract") opts.contract = argv[++i] || "";
    else if (a === "--out") opts.out = argv[++i] || "";
  }
  return opts;
}

function resolveWorkspacePath(workspaceRoot, rawPath) {
  const absRoot = path.resolve(workspaceRoot);
  if (!rawPath || typeof rawPath !== "string") {
    throw new Error("path must be a non-empty string");
  }
  let p = rawPath.replace(/\\/g, "/");
  // Map canonical container path /workspace/... into the actual workspaceRoot
  if (p === "/workspace") {
    p = ".";
  } else if (p.startsWith("/workspace/")) {
    p = p.slice("/workspace/".length);
  }
  const resolved = path.resolve(absRoot, p);
  const rel = path.relative(absRoot, resolved);
  if (rel.startsWith("..") || path.isAbsolute(rel)) {
    throw new Error(`path escapes workspace: ${rawPath}`);
  }
  return resolved;
}

function truncateText(text, keepTail = false) {
  let lines = text.split("\n");
  let truncated = false;
  if (lines.length > MAX_LINES) {
    lines = keepTail ? lines.slice(-MAX_LINES) : lines.slice(0, MAX_LINES);
    truncated = true;
  }
  let out = lines.join("\n");
  if (Buffer.byteLength(out, "utf8") > MAX_BYTES) {
    const buf = Buffer.from(out, "utf8");
    const sliced = keepTail ? buf.subarray(buf.length - MAX_BYTES) : buf.subarray(0, MAX_BYTES);
    out = sliced.toString("utf8");
    truncated = true;
  }
  if (truncated) {
    out += "\n[Output truncated to pi 2000-line / 50KB limit]";
  }
  return out;
}

function execRead(workspaceRoot, args) {
  try {
    const fp = resolveWorkspacePath(workspaceRoot, args.path);
    if (!fs.existsSync(fp)) {
      return `Error: File not found: ${args.path}`;
    }
    const stat = fs.statSync(fp);
    if (stat.isDirectory()) {
      return `Error: Path is a directory: ${args.path}`;
    }
    let content = fs.readFileSync(fp, "utf8");
    const lines = content.split("\n");
    const offset = Number.isInteger(args.offset) && args.offset > 0 ? args.offset - 1 : 0;
    const limit = Number.isInteger(args.limit) && args.limit > 0 ? args.limit : lines.length;
    const sliced = lines.slice(offset, offset + limit).join("\n");
    return truncateText(sliced, false);
  } catch (err) {
    return `Error: ${err.message}`;
  }
}

function execWrite(workspaceRoot, args) {
  try {
    const fp = resolveWorkspacePath(workspaceRoot, args.path);
    if (typeof args.content !== "string") {
      return "Error: write requires string 'content'";
    }
    fs.mkdirSync(path.dirname(fp), { recursive: true });
    fs.writeFileSync(fp, args.content, "utf8");
    const bytes = Buffer.byteLength(args.content, "utf8");
    return `Successfully wrote ${bytes} bytes to ${args.path}.`;
  } catch (err) {
    return `Error: ${err.message}`;
  }
}

function execEdit(workspaceRoot, args) {
  try {
    const fp = resolveWorkspacePath(workspaceRoot, args.path);
    if (!fs.existsSync(fp)) {
      return `Error: File not found: ${args.path}`;
    }
    if (!Array.isArray(args.edits) || args.edits.length === 0) {
      return "Error: edit requires a non-empty 'edits' array of {oldText, newText}";
    }
    const original = fs.readFileSync(fp, "utf8");
    const matches = [];
    for (let i = 0; i < args.edits.length; i++) {
      const ed = args.edits[i];
      if (!ed || typeof ed.oldText !== "string" || typeof ed.newText !== "string") {
        return `Error: edits[${i}] must have string oldText and newText`;
      }
      if (ed.oldText.length === 0) {
        return `Error: edits[${i}].oldText must not be empty`;
      }
      const firstIdx = original.indexOf(ed.oldText);
      if (firstIdx === -1) {
        return `Error: Could not find exact match for edits[${i}].oldText in ${args.path}`;
      }
      const secondIdx = original.indexOf(ed.oldText, firstIdx + 1);
      if (secondIdx !== -1) {
        return `Error: Found multiple occurrences of edits[${i}].oldText in ${args.path}. Provide more surrounding context.`;
      }
      matches.push({ start: firstIdx, end: firstIdx + ed.oldText.length, newText: ed.newText, index: i });
    }

    // Check for overlapping regions against the original file (exact pi 1.9.0 rule)
    matches.sort((a, b) => a.start - b.start);
    for (let i = 1; i < matches.length; i++) {
      if (matches[i].start < matches[i - 1].end) {
        return `Error: Overlapping edits detected in ${args.path} (edits[${matches[i - 1].index}] and edits[${matches[i].index}])`;
      }
    }

    let updated = original;
    for (let i = matches.length - 1; i >= 0; i--) {
      const m = matches[i];
      updated = updated.slice(0, m.start) + m.newText + updated.slice(m.end);
    }
    fs.writeFileSync(fp, updated, "utf8");
    return `Successfully replaced ${matches.length} block(s) in ${args.path}.`;
  } catch (err) {
    return `Error: ${err.message}`;
  }
}

function execBash(workspaceRoot, args) {
  if (typeof args.command !== "string" || !args.command.trim()) {
    return "Error: bash requires a non-empty string 'command'";
  }
  const timeoutMs = Number.isFinite(args.timeout) && args.timeout > 0 ? args.timeout * 1000 : 60000;
  const res = spawnSync("bash", ["-lc", args.command], {
    cwd: path.resolve(workspaceRoot),
    env: {
      ...process.env,
      GOPROXY: "off",
      GOWORK: "off",
    },
    encoding: "utf8",
    timeout: timeoutMs,
    maxBuffer: 4 * 1024 * 1024,
  });

  let combined = (res.stdout || "") + (res.stderr || "");
  if (res.error) {
    combined += `\nError: ${res.error.message}`;
  }
  if (res.status !== 0 && res.status !== null) {
    if (combined && !combined.endsWith("\n")) combined += "\n";
    combined += `Command exited with code ${res.status}`;
  }
  return truncateText(combined, true);
}

function makeCallId(taskId, turnIdx, callIdx) {
  const h = crypto
    .createHash("sha256")
    .update(`${taskId}:${turnIdx}:${callIdx}`)
    .digest("hex")
    .slice(0, 24);
  return `call_${h}`;
}

function main() {
  const opts = parseArgs(process.argv.slice(2));
  if (!opts.task || !opts.plan || !opts.contract || !opts.out) {
    console.error("Missing required flags: --task --plan --contract --out");
    process.exit(2);
  }

  const task = JSON.parse(fs.readFileSync(opts.task, "utf8"));
  const plan = JSON.parse(fs.readFileSync(opts.plan, "utf8"));
  const contract = JSON.parse(fs.readFileSync(opts.contract, "utf8"));

  if (!Array.isArray(plan.turns) || plan.turns.length === 0) {
    throw new Error("plan.json must contain a non-empty 'turns' array");
  }

  const allowedTools = new Set(contract.tool_names || ["read", "bash", "edit", "write"]);
  const messages = [
    { role: "system", content: contract.system_prompt },
    { role: "user", content: [{ type: "text", text: task.prompt }] },
  ];

  for (let tIdx = 0; tIdx < plan.turns.length; tIdx++) {
    const turn = plan.turns[tIdx];
    const toolCallsIn = Array.isArray(turn.tool_calls) ? turn.tool_calls : [];
    const formattedCalls = [];
    const toolResults = [];

    for (let cIdx = 0; cIdx < toolCallsIn.length; cIdx++) {
      const tc = toolCallsIn[cIdx];
      const name = tc.name || tc.function?.name;
      if (!allowedTools.has(name)) {
        throw new Error(`turn ${tIdx}: unsupported tool '${name}' (allowed: ${[...allowedTools].join(",")})`);
      }
      let rawArgs = tc.arguments ?? tc.function?.arguments ?? {};
      let argObj = typeof rawArgs === "string" ? JSON.parse(rawArgs) : rawArgs;
      const callId = makeCallId(task.id, tIdx, cIdx);

      formattedCalls.push({
        id: callId,
        type: "function",
        function: {
          name,
          arguments: JSON.stringify(argObj),
        },
      });

      let output = "";
      if (name === "read") output = execRead(opts.workspace, argObj);
      else if (name === "write") output = execWrite(opts.workspace, argObj);
      else if (name === "edit") output = execEdit(opts.workspace, argObj);
      else if (name === "bash") output = execBash(opts.workspace, argObj);
      else output = `Error: unsupported tool ${name}`;

      toolResults.push({
        role: "tool",
        tool_call_id: callId,
        name,
        content: output,
      });
    }

    const assistantMsg = {
      role: "assistant",
      content: turn.content ? String(turn.content) : null,
    };
    if (turn.reasoning_content && String(turn.reasoning_content).trim() !== "") {
      assistantMsg.reasoning_content = String(turn.reasoning_content).trim();
    }
    if (formattedCalls.length > 0) {
      assistantMsg.tool_calls = formattedCalls;
    }

    messages.push(assistantMsg);
    for (const tr of toolResults) {
      messages.push(tr);
    }
  }

  const record = {
    task_id: task.id,
    category: task.category,
    source: plan.source || "astra-replay",
    model: plan.model || "gpt-6.2-astra-max",
    passed: false,
    messages,
  };

  fs.mkdirSync(path.dirname(path.resolve(opts.out)), { recursive: true });
  fs.writeFileSync(opts.out, JSON.stringify(record) + "\n", "utf8");
}

main();
