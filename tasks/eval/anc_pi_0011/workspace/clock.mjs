export function toMillis(stamp) {
 const [clock, fraction] = stamp.split(".");
 const [hours,minutes,seconds]=clock.split(":").map(Number);
 return (hours*3600+minutes*60+seconds)*1000+Number(fraction);
}
