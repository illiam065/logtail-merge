# logtail-merge

Tails several log files at once and prints their lines in timestamp order.
The leading timestamp of each line is parsed; records without one are skipped.

    go build ./...
    ./logtail-merge /var/log/a.log /var/log/b.log --follow

`--follow` polls for appended lines, `--from-start` replays existing content,
`--interval` sets the poll delay and `--ts-layout` adds a custom time format.
Files are re-read from the current offset, so rotated paths keep the old
handle until the process restarts.

    go test ./...
