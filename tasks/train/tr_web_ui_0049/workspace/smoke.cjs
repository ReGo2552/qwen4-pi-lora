'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./mirror-gallery.js');
const source = [];
const option = "1";
assert.equal(String(calculate(source, option)), "E1:0");
console.log("mirror-gallery: public example OK");
