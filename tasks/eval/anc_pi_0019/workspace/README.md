# Non-destructive cue desk history

Entry point: `node cli.mjs`. Runs locally without dependencies.

Event example: {"op":"cue.label","track":"music","cue":"a","value":"New start"}
History commands are {"op":"undo"} and {"op":"redo"}. The counters are counts of effective steps backwards and forwards, not the length of the input action log. example/session.json contains a small, editable session with two tracks.
