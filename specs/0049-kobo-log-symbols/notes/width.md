# Risk Test: Symbol Width in a Herdr Pane

Run on 2026-12-23 with `hc 0.1.23`. The terminal reports itself as
`ghostty 1.3.2-dev`, with `LANG=en_US.UTF-8`.

## The assumption

Each symbol of the log is drawn one column wide in a Herdr pane. `●`,
`▶`, `★` and `→` have ambiguous width in Unicode. `⏸` and `⚠` have
emoji forms that some fonts draw two columns wide. A wider symbol
would push the text after it out of line.

## What ran

A Python script, run with `hc run` in a new Herdr terminal, put the
terminal in raw mode. For each symbol it cleared the line, wrote the
symbol at column 1 and sent `ESC [6n`. The terminal's cursor position
report gave the column after the symbol, so the symbol's width is that
column minus 1. `⏳` was the control, as the brief says it is two
columns wide.

```python
for s in SYMBOLS:
    os.write(fd, b"\r\x1b[2K" + s.encode())
    results.append((s, f"U+{ord(s):04X}", cursor_col(fd) - 1))
```

## What came back

```text
▶ U+25B6 width=1
↻ U+21BB width=1
✓ U+2713 width=1
✗ U+2717 width=1
⏸ U+23F8 width=1
! U+0021 width=1
● U+25CF width=1
★ U+2605 width=1
→ U+2192 width=1
⚠ U+26A0 width=1
⏳ U+23F3 width=2
```

## What it means

**Passed.** Each symbol of the set moves the cursor one column. The
control moved it two, so the test can see a wide symbol. kobo writes
each symbol alone, without U+FE0F. That emoji variation selector would
ask for the two-column form. The plan does not change.
