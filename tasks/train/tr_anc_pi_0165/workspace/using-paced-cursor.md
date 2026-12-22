# paced_cursor

The animator previews a polyline at constant distance speed in a non-square display metric. Segment length is hypot(dx*axes[0],dy*axes[1]); repeated adjacent points take zero time. For each fraction in [0,1], locate the position by cumulative length, interpolate original unscaled coordinates, and return [x,y] rounded to five decimals. Return the first point for a path of total length zero; fraction 1 gives the last endpoint. Do not assign equal time to every drawn segment.

## Local invocation

The first stage is in metric_lengths.mjs; distance_cursor.mjs computes the published result. The input
format is shared by the batch and single-record callers; emit valid JSON and
do not reorder a whole spool merely to make one record easier to process.

```sh
jq -c '.[0].input' paced_cursor_regressions.json | node paced_cursor.mjs --records
node paced_cursor.mjs --catalog paced_cursor_regressions.json
```

The example catalog is also used by the nightly local smoke check. Its labels
refer to reviewed cases and must not be changed by the exporter. A collection
contains the same values as a stream, enclosed in one outer array.
