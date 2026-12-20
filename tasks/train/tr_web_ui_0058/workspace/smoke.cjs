'use strict';
const assert = require('node:assert/strict');
const { calculate } = require('./lacing-card.js');
const source = [];
const option = "";
assert.equal(String(calculate(source, option)), "0 @ -");
console.log("lacing-card: public example OK");
