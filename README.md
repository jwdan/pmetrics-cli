# pmetrics-cli

Prompt Metrics Reporter scans a directory of prompt text files and ranks them by repetition. It is meant for quick audits of prompt collections before tuning or deduplicating them.

## What it reports

- Word and non-empty line counts per file.
- Unique-word ratio expressed as repetition percentage.
- The most frequent token for each prompt.
- Prompts sorted by repetition, with `--top` limiting the table.

Blank files are kept in the scan and show zero counts. Hidden files and subdirectories are skipped. Tokenization is case-insensitive and splits on punctuation, so `Plan, plan!` contributes two `plan` tokens.

## Usage

```sh
go install github.com/jwdan/pmetrics-cli@latest
pmetrics prompts/ --top 10
```

Example output:

```text
PROMPT        WORDS  LINES  REPEAT  TOP_TOKEN
draft-02.txt     18      4   44.4%  the(4)
draft-01.txt     24      6   25.0%  prompt(3)
```

`--top` must be a positive integer. The command exits with status 1 when the directory cannot be read or contains no prompt files, and status 2 for invalid arguments.

## Limits

The scanner is intentionally shallow: it reads regular files in one directory, does not follow subdirectories, and treats every file as UTF-8 text. Very large collections are processed one file at a time.

## Tests

```sh
go test ./...
```
