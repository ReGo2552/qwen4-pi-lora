import {exceptions,week} from "./calendar.mjs";
export function hoursOn(iso) {
 const special = exceptions[iso];
 const dow = new Date(iso+"T12:00:00Z").getUTCDay();
 const hours = special?.hours ?? week[dow];
 return {date:iso, hours, reason:special?.event ?? "Weekly timetable"};
}
