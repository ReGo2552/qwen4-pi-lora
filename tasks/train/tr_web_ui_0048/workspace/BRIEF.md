# Thread crossings

Build `thread-bridges.js` as a standalone offline browser script. `panel.js` calls
`calculate(source, setting)` and displays the resulting string verbatim.
For the local sample script export the same function via CommonJS when available.
The form, responsive layout and event bindings are part of the starter; do not replace them.

Input representation: sorted unique zero-based row-major indices of enabled cells of a 4 by 4 board; setting is the option field text.
Public sample: [[], "single", "0"] (input, option, result).
