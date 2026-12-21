# Freelance Timesheet Rollup

This standard-library Go CLI reads newline-delimited `project,minutes` entries from standard input, combines repeated projects, and prints projects in descending order of total minutes. Equal totals are sorted alphabetically. The final line contains the grand total.

Blank lines, missing or extra fields, empty project names, non-integer minutes, and zero or negative minutes are rejected with the input line number and a nonzero exit status. Empty input produces no output.

## Example

Input:

```text
Design,30
Development,60
Design,15
```

Launch command:

```sh
go run main.go < timesheet.txt
```

Output:

```text
Development,60
Design,45
Grand total,105
```

## Tests

Run the Go compilation and package tests with:

```sh
go test main.go main_test.go
```

The executable cases in `tests.json` include aggregation, ties, empty input, line numbers, integer overflow and malformed rows.

## Development

Built with AI assistance in DevGuild. The test suite runs in an isolated container.
