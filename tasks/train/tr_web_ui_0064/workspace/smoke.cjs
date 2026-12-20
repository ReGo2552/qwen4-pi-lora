'use strict';
const assert=require('node:assert/strict');
const {createCaptionSession}=require('./caption-session.js');
const s=createCaptionSession();s.begin();assert.equal(s.mayPublish(false),false);
assert.equal(s.publish('draft'),false);s.end();
assert.equal(s.mayPublish(true),false);assert.equal(s.publish('  Café  '),true);
assert.equal(s.publish('   '),false);assert.deepEqual(s.snapshot().entries,['Café']);
console.log('caption-session: public example OK');
