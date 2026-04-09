# File Scanner (Go)

## Example

```bash
go run main.go ./sample-dir
```

Example output:

```text
Scanning: ./sample-dir
Found 247 files (18.3 MB)

By extension:
  .pdf      82 files   12.1 MB
  .md       64 files    1.4 MB
  .go       53 files    0.9 MB
  .txt      48 files    3.9 MB

Duplicates:
  notes.md (3 copies, 4.2 KB each)
  photo.jpg (2 copies, 1.1 MB each)
```

## Overview

This mini-project is a command-line file scanner written in Go. It recursively scans a directory and reports:

- Total file count and total size
- Size and count grouped by file extension
- Duplicate files (same content hash)

## Project Structure

- `main.go`: Full scanner implementation
- `go.mod`: Module and Go version

## How It Works (Summary)

This project follows the same flow as the ByteLearn "Build a File Scanner" lesson:

1. Define data models
   - `FileInfo` stores path, size, extension, and hash.
   - `ExtStats` tracks count and total size per extension.
2. Walk the directory tree
   - `filepath.Walk` recursively collects file paths.
   - Unreadable files are skipped to keep scanning robust.
3. Hash each file
   - Files are opened and streamed into an MD5 hasher with `io.Copy`.
   - Streaming avoids loading whole files into memory.
4. Process files concurrently
   - One goroutine per file gathers metadata and hash.
   - Results are sent through a channel and synchronized with `sync.WaitGroup`.
5. Analyze and print report
   - Aggregate totals and extension stats using maps.
   - Group by hash to detect duplicates.
6. Wire up CLI entrypoint
   - Use the provided directory argument when present.
   - Default to the current directory when no argument is passed.
   - Scan, process, analyze, and print final report.

## Run

```bash
go run main.go [directory]
```

Example:

```bash
go run main.go ./
```

Run without an argument (scans current directory):

```bash
go run main.go
```

## Build Binary

```bash
go build -o filescan main.go
```

Then run:

```bash
./filescan [directory]
```

On Windows PowerShell:

```powershell
.\filescan.exe [directory]
```

## Reference

Tutorial source used for this summary:

- https://bytelearn.dev/go-essentials/build-file-scanner
