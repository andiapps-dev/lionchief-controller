#!/bin/bash
set -e

# vet, build and test with the same coverage gate CI enforces. dial.go opens
# real Bluetooth sockets and is excluded from the total.

MIN_COVERAGE="${MIN_COVERAGE:-95}"

go vet ./...
go build -o /dev/null ./...

go test -coverprofile=coverage.out ./...
grep -v '/dial\.go:' coverage.out > coverage.filtered.out
go tool cover -html=coverage.filtered.out -o coverage.html

TOTAL=$(go tool cover -func=coverage.filtered.out | tail -1 | awk '{print $3}' | tr -d '%')
echo "Total coverage (excluding dial.go): ${TOTAL}%"

awk -v total="$TOTAL" -v min="$MIN_COVERAGE" 'BEGIN { exit (total + 0 >= min + 0) ? 0 : 1 }' || {
	echo "Coverage ${TOTAL}% is below the ${MIN_COVERAGE}% target" >&2
	exit 1
}
