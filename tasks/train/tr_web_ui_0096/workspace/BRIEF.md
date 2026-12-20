# Sample block meter

Build `audio-blocks.js` as a standalone offline browser script. `panel.js` calls
`calculate(source, setting)` and displays the resulting string verbatim.
For the local sample script export the same function via CommonJS when available.
The form, responsive layout and event bindings are part of the starter; do not replace them.

Input representation: two decimal strings supplied by numeric inputs.
Public sample: ["10", "4", "2:2:2"] (input, option, result).
