# Two-sided label

Build `flipcard-proof.js` as a standalone offline browser script. `panel.js` calls
`calculate(source, setting)` and displays the resulting string verbatim.
For the local sample script export the same function via CommonJS when available.
The form, responsive layout and event bindings are part of the starter; do not replace them.

Input representation: chronological array of [command, value] string pairs; second argument unused.
Public sample: [[], "", "front:- [clean] / front=- / back=-"] (input, option, result).
