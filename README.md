# conval - The CONtest eVALuator

This little Go library helps to evaluate the log files from amateur radio contests in several ways:

- calculate the score of a log file based on a given rule set
- show the performance over time of a contest log file
- calculate statistics for a contest log file

Log files can be provided in [Cabrillo](https://wwrof.org/cabrillo/) format. The results are either provided as plain text, YAML, or JSON, and, where applicable, as CSV.

## Use as a Go Library

To include `conval` into your own projects as a library:

```shell
go get github.com/ftl/conval
```

### Exchange field sizes

An exchange can give an input or table column a suggested width in characters.
List the widths in the same order as `fields`. Use zero or omit a trailing width
when there is no hint.

```yaml
exchange:
  - fields: [[rst], [serial]]
    field_lengths: [3, 4]
```

`Definition.ExchangeFieldLengths()` returns the largest positive hint for each
column in `Definition.ExchangeFields()`, or zero if none was given. The hints
do not change which values are accepted or how they are scored.

## Use as a CLI Tool

`conval` also includes a simple CLI tool that is mainly used to demonstrate the integration of the library.

Build it:

```shell
go build -o conval ./cmd
```

Simply run it:

```shell
go run ./cmd
```

## License
This software is published under the [MIT License](https://www.tldrlegal.com/l/mit).

Copyright [Florian Thienel](http://thecodingflow.com/)
