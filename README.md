# humanize

[![Go Reference](https://pkg.go.dev/badge/github.com/pietro-a/humanize.svg)](https://pkg.go.dev/github.com/pietro-a/humanize)
[![Go Version](https://img.shields.io/github/go-mod/go-version/pietro-a/humanize?style=flat-square)](https://github.com/pietro-a/humanize)
[![Latest Release](https://img.shields.io/github/v/release/pietro-a/humanize?style=flat-square)](https://github.com/pietro-a/humanize/releases)
[![License](https://img.shields.io/github/license/pietro-a/humanize?style=flat-square)](https://github.com/pietro-a/humanize/blob/main/LICENSE)

Small Go helpers for parsing and formatting human-readable values from configuration.

Currently, `humanize` provides duration and byte-size packages.

## Duration

Package: `github.com/pietro-a/humanize/duration`

Parse human-readable durations such as `1h28m`, `3600s`, or `28` (seconds) into seconds and `time.Duration`:

```go
d, err := duration.New("1h28m")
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
* `d` — days

A number without a unit is interpreted as seconds. Each unit can be specified at most once, so values such as `1h2m2h` are rejected.

An empty value, malformed input, negative values, and durations that exceed the range of `time.Duration` are rejected.

## Byte size

Package: `github.com/pietro-a/humanize/bytesize`

Parse human-readable byte sizes such as `120MiB`, `10GB`, or `4096`:

```go
size, err := bytesize.New("120MiB")
if err != nil {
    // handle error
}

size.Bytes() // 125829120
```

Supported units:

| Unit  | Meaning                 |
| ----- | ----------------------- |
| `B`   | bytes                   |
| `kB`  | kilobytes (1000 bytes)  |
| `KB`  | kilobytes (1024 bytes)  |
| `KiB` | kibibytes (1024 bytes)  |
| `MB`  | megabytes (1000² bytes) |
| `MiB` | mebibytes (1024² bytes) |
| `GB`  | gigabytes (1000³ bytes) |
| `GiB` | gibibytes (1024³ bytes) |
| `TB`  | terabytes (1000⁴ bytes) |
| `TiB` | tebibytes (1024⁴ bytes) |

A number without a unit is interpreted as bytes.

Byte sizes can be formatted using either IEC or SI units:

```go
size.IEC() // "114.98GiB"
size.SI()  // "123.46GB"
size.String() // same as size.IEC()
```

## License

See [LICENSE](LICENSE).
