'use strict';
// Preserve the distinction between absent alt and an explicitly decorative image.
function describe(decorative, draft) {
  const clean = draft.trim();
  if (decorative) {
    return { alternative: null, message: 'Decorative', locked: true };
  }
  if (!clean) {
    return { alternative: null, message: 'Missing', locked: false };
  }
  return { alternative: clean, message: 'Described', locked: false };
}
if (typeof module !== 'undefined') module.exports = { describe };
