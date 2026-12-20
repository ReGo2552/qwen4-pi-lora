/**
 * A cue desk document is edited in place by small commands.
 * Public replay() maintains separate undo/redo history for the effective changes.
 * All input and stored documents consist only of JSON values.
 *
 * The producer stores a list of operations, not a series of document copies.
 * A track owns its cues and tags; transfer can move cues between tracks.
 * Track and cue view order is significant when a session is displayed.
 *
 * Consumers:
 * - the studio terminal replays actions to print a JSON snapshot;
 * - the desktop panel reads undo and redo counts to enable buttons;
 * - the archive reader supplies the initial saved document.
 */
function findTrack(state, id) {
  return state.tracks.find(track => track.id === id);
}

function findCue(track, id) {
  if (!track) return undefined;
  return track.cues.find(cue => cue.id === id);
}

function isText(value) {
  return typeof value === "string";
}

function isLabel(value) {
  return isText(value) && value.trim().length > 0;
}

function isCount(value) {
  return Number.isInteger(value) && value >= 0;
}

function within(value, low, high) {
  return Number.isFinite(value) && value >= low && value <= high;
}

function writeValue(target, property, next) {
  if (!target || target[property] === next) return false;
  target[property] = next;
  return true;
}

function moveItem(list, source, dest) {
  if (!Number.isInteger(dest) || dest < 0 || dest >= list.length) return false;
  if (source < 0 || source === dest) return false;
  const [picked] = list.splice(source, 1);
  list.splice(dest, 0, picked);
  return true;
}

function newTrack(id, name) {
  return {
    id,
    name,
    muted: false,
    solo: false,
    gain: 1,
    tags: [],
    cues: []
  };
}

function newCue(id, label, at) {
  return {
    id,
    label,
    at,
    length: 0,
    enabled: true,
    notes: ""
  };
}

function projectRename(state, cmd) {
  if (!isLabel(cmd.value)) return false;
  return writeValue(state, "name", cmd.value);
}

function projectCredit(state, cmd) {
  if (!isText(cmd.value)) return false;
  return writeValue(state, "credit", cmd.value);
}

function trackAdd(state, cmd) {
  if (!isLabel(cmd.track) || !isLabel(cmd.name)) return false;
  if (findTrack(state, cmd.track)) return false;
  state.tracks.push(newTrack(cmd.track, cmd.name));
  return true;
}

function trackDrop(state, cmd) {
  const pos = state.tracks.findIndex(track => track.id === cmd.track);
  if (pos < 0) return false;
  state.tracks.splice(pos, 1);
  return true;
}

function trackMove(state, cmd) {
  const pos = state.tracks.findIndex(track => track.id === cmd.track);
  return moveItem(state.tracks, pos, cmd.to);
}

function trackDuplicate(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track || !isLabel(cmd.as) || findTrack(state, cmd.as)) return false;
  const copy = structuredClone(track);
  copy.id = cmd.as;
  if (isLabel(cmd.name)) copy.name = cmd.name;
  state.tracks.splice(state.tracks.indexOf(track) + 1, 0, copy);
  return true;
}

function tagAdd(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track || !isLabel(cmd.tag)) return false;
  if (track.tags.includes(cmd.tag)) return false;
  track.tags.push(cmd.tag);
  return true;
}

function tagRemove(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track) return false;
  const pos = track.tags.indexOf(cmd.tag);
  if (pos < 0) return false;
  track.tags.splice(pos, 1);
  return true;
}

function tagRename(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track || !isLabel(cmd.value)) return false;
  const pos = track.tags.indexOf(cmd.tag);
  if (pos < 0 || track.tags.includes(cmd.value)) return false;
  track.tags[pos] = cmd.value;
  return true;
}

function cueAdd(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track || !isLabel(cmd.cue) || !isLabel(cmd.label)) return false;
  if (!isCount(cmd.at) || findCue(track, cmd.cue)) return false;
  track.cues.push(newCue(cmd.cue, cmd.label, cmd.at));
  return true;
}

function cueDrop(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track) return false;
  const pos = track.cues.findIndex(cue => cue.id === cmd.cue);
  if (pos < 0) return false;
  track.cues.splice(pos, 1);
  return true;
}

function cueMove(state, cmd) {
  const track = findTrack(state, cmd.track);
  if (!track) return false;
  const pos = track.cues.findIndex(cue => cue.id === cmd.cue);
  return moveItem(track.cues, pos, cmd.to);
}

function cueTransfer(state, cmd) {
  const source = findTrack(state, cmd.track);
  const target = findTrack(state, cmd.toTrack);
  if (!source || !target || source === target) return false;
  const cue = findCue(source, cmd.cue);
  if (!cue || findCue(target, cmd.cue)) return false;
  source.cues.splice(source.cues.indexOf(cue), 1);
  target.cues.push(cue);
  return true;
}

function trackName(state, cmd) {
  const item = findTrack(state, cmd.track);
  if (!item) return false;
  if (!(isLabel(cmd.value))) return false;
  return writeValue(item, "name", cmd.value);
}

function trackMuted(state, cmd) {
  const item = findTrack(state, cmd.track);
  if (!item) return false;
  if (!(typeof cmd.value === "boolean")) return false;
  return writeValue(item, "muted", cmd.value);
}

function trackSolo(state, cmd) {
  const item = findTrack(state, cmd.track);
  if (!item) return false;
  if (!(typeof cmd.value === "boolean")) return false;
  return writeValue(item, "solo", cmd.value);
}

function trackGain(state, cmd) {
  const item = findTrack(state, cmd.track);
  if (!item) return false;
  if (!(within(cmd.value, 0, 4))) return false;
  return writeValue(item, "gain", cmd.value);
}

function cueLabel(state, cmd) {
  const item = findCue(findTrack(state, cmd.track), cmd.cue);
  if (!item) return false;
  if (!(isLabel(cmd.value))) return false;
  return writeValue(item, "label", cmd.value);
}

function cueAt(state, cmd) {
  const item = findCue(findTrack(state, cmd.track), cmd.cue);
  if (!item) return false;
  if (!(isCount(cmd.value))) return false;
  return writeValue(item, "at", cmd.value);
}

function cueLength(state, cmd) {
  const item = findCue(findTrack(state, cmd.track), cmd.cue);
  if (!item) return false;
  if (!(isCount(cmd.value))) return false;
  return writeValue(item, "length", cmd.value);
}

function cueEnabled(state, cmd) {
  const item = findCue(findTrack(state, cmd.track), cmd.cue);
  if (!item) return false;
  if (!(typeof cmd.value === "boolean")) return false;
  return writeValue(item, "enabled", cmd.value);
}

function cueNotes(state, cmd) {
  const item = findCue(findTrack(state, cmd.track), cmd.cue);
  if (!item) return false;
  if (!(isText(cmd.value))) return false;
  return writeValue(item, "notes", cmd.value);
}

const commands = new Map([
  ["project.rename", projectRename],
  ["project.credit", projectCredit],
  ["track.add", trackAdd],
  ["track.drop", trackDrop],
  ["track.move", trackMove],
  ["track.duplicate", trackDuplicate],
  ["tag.add", tagAdd],
  ["tag.remove", tagRemove],
  ["tag.rename", tagRename],
  ["cue.add", cueAdd],
  ["cue.drop", cueDrop],
  ["cue.move", cueMove],
  ["cue.transfer", cueTransfer],
  ["track.name", trackName],
  ["track.muted", trackMuted],
  ["track.solo", trackSolo],
  ["track.gain", trackGain],
  ["cue.label", cueLabel],
  ["cue.at", cueAt],
  ["cue.length", cueLength],
  ["cue.enabled", cueEnabled],
  ["cue.notes", cueNotes]
]);

function replaceWithHistory(source, target, current) {
  if (source.length === 0) return current;
  target.push(current);
  return source.pop();
}

function route(state, cmd) {
  const handler = commands.get(cmd.op);
  if (!handler) return false;
  return handler(state, cmd);
}

export function replay(initial, actions) {
  let state = structuredClone(initial);
  const past = [];
  const future = [];

  for (const cmd of actions) {
    if (cmd.op === "undo") {
      state = replaceWithHistory(past, future, state);
      continue;
    }
    if (cmd.op === "redo") {
      state = replaceWithHistory(future, past, state);
      continue;
    }

    const before = { ...state };
    const changed = route(state, cmd);
    future.length = 0;
    if (changed) {
      past.push(before);
    }
  }

  return {
    state,
    undo: past.length,
    redo: future.length
  };
}
