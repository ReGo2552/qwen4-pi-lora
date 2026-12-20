'use strict';
const LIMIT = 999999;
function parseHundredths(raw, locale) {
  const text = raw.trim();
  const pattern = locale === 'ru' ? /^([+-]?)(\d+)(?:,(\d{1,2}))?$/ : /^([+-]?)(\d+)(?:\.(\d{1,2}))?$/;
  const match=pattern.exec(text);
  if (!match) return null;
  const whole=Number(match[2]), fraction=Number((match[3] || '').padEnd(2,'0'));
  const sign=match[1] === '-' ? -1 : 1;
  const cents=sign * whole*100+fraction;
  return Number.isSafeInteger(cents) && Math.abs(cents)<=LIMIT ? cents || 0 : null;
}
function formatHundredths(cents, locale) {
  const magnitude=Math.abs(cents);
  return (cents<0?'-':'')+Math.floor(magnitude/100)+(locale==='ru'?',':'.')+String(magnitude%100).padStart(2,'0');
}
if (typeof module !== 'undefined') module.exports={parseHundredths,formatHundredths};
