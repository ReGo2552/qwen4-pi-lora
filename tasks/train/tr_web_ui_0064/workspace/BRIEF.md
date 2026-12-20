# Caption session
Add caption-session.js. Expose createCaptionSession() to the browser and export it in CommonJS for smoke.cjs.
begin()/end() change composing state. mayPublish(nativeFlag) must respect both the tracked state and the native flag.
publish(text) returns true only for an accepted nonblank entry outside composition, and snapshot() returns {composing,entries}.
The textarea, event wiring, local styles and list rendering are provided. Replace the nonpublishing preview fallback in index.html with the script element.
