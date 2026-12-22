# pattern_loop_tape

Fix the cue tracker’s unrolled playback. Rows have a cue and an optional text effect. Only E60 sets the current loop start to this row; E61 through E6F are end markers requesting 1–15 additional passes (hexadecimal). Before the first marker the loop start is row 0. On the first visit to an end marker initialise its remaining count; if positive, decrement and jump to the current start, otherwise clear that marker’s counter and advance. Each visited row emits [row,cue], including markers. Stop at end of pattern or the given budget; return the trace and whether the pattern ended, even when both limits coincide.

## Local invocation

The first stage is in effect_bytes.mjs; tracker_clock.mjs computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' pattern_loop_tape_regressions.json | node pattern_loop_tape.mjs --records
node pattern_loop_tape.mjs --catalog pattern_loop_tape_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
