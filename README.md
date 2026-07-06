# safeextract-go

A small Go CLI for safe tar extraction.

safeextract unpacks tar archives after rejecting absolute paths, parent segments, and links. It is intended for audit bundles that arrive from outside your environment.

go run . bundle.tar --dir out/

The extractor writes only regular files and directories, uses conservative permissions, and exits non-zero on the first unsafe entry.

go test ./...
