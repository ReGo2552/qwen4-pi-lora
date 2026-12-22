# serial_calendar

В импортёре табличных дат даты — неотрицательные serial numbers двух систем. Система 1900 задаёт день 0 как 1899-12-31, но включает фиктивный день 60 = 1900-02-29; 61 = 1900-03-01. Система 1904 задаёт 0 = 1904-01-01 без фиктивного дня. Долю суток округли до ближайшей минуты (половину вверх) и перенеси 1440 минут в СЛЕДУЮЩИЙ серийный день до преобразования даты. Выдай строки YYYY-MM-DD HH:MM; часовые пояса не применять.

## Local invocation

The first stage is in minute_rollover.mjs; sheet_epoch.mjs computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' serial_calendar_regressions.json | node serial_calendar.mjs --records
node serial_calendar.mjs --catalog serial_calendar_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
