# humanize

Small Go helpers for parsing human-readable values from configuration.

Currently, `humanize` provides a duration package for parsing time intervals such as `1h28m`, `3600s`, or `28` (seconds).

## Duration

Package: `github.com/pietro-a/humanize/pkg/duration`

Parse human-readable durations into seconds and `time.Duration`:

```go
d, err := duration.NewDuration("1h28m")
if err != nil {
    // handle error
}

d.Seconds()  // 5280
d.Duration() // 1h28m0s
```

Supported units:

* `s` — seconds
* `m` — minutes
* `h` — hours
* `d` — days (24 hours)

A number without a unit is interpreted as seconds:

```text
28       → 28 seconds
3600s    → 3600 seconds
1h28m    → 5280 seconds
1d2h     → 93600 seconds
```

Each unit can be specified at most once, so values such as `1h2m2h` are rejected.

An empty value, malformed input, negative values, and durations that exceed the range of `time.Duration` are rejected.

## License

See [LICENSE](LICENSE).
