#!/usr/bin/env bash
# Regenerates every number in q5-balls.md. Usage: ./run-balls.sh
set -euo pipefail
cd "$(dirname "$0")"
REC=../../../recordings
O=out/balls
mkdir -p $O
go run ./cmd/ball-tracks  $REC $O/tracks          > $O/tracks.txt
go run ./cmd/ball-oq5     $REC $O/tracks/ends.tsv > $O/oq5.txt
go run ./cmd/ball-lanegeo $REC $O/tracks/lanes.tsv > $O/lanegeo.txt
go run ./cmd/ball-oracle  $REC                    > $O/oracle.txt
go run ./cmd/ball-rule    $REC                    > $O/rule.txt
go run ./cmd/ball-exposure $REC | grep -v '^    ' > $O/exposure.txt
go run ./cmd/ball-damage  $REC                    > $O/damage.txt
go run ./cmd/ball-hits    $REC $O                 > $O/hits.txt
go run ./cmd/ball-hits    $REC /tmp/ball-hits-spot 18553-cf4bde 88 18555-f8f418 366 18561-68a7eb 106 18560-230905 335 18545-dea1d8 14 | sed -n '/spot check/,$p' > $O/spot.txt
