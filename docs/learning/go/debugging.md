# Debugging Go: reading variables

A debugger pauses the program so you can look at real values. Delve is the Go
debugger, and editors such as Neovim and VS Code show what Delve reads.

## A paused line has not finished running

When the debugger stops on a line, that line still has to finish. A variable gets its
value only when its whole statement is done, even if the statement covers many lines.

In `TestReady_DependsOnDatabase`, `tests := []struct{...}{...}` covers several lines.
Go builds the whole slice first, then assigns it to `tests`. Pausing on a line inside
the statement showed this:

```text
tests = (loaded 64/4332264048) []struct {... (unreadable invalid length: -507997...)
```

The slice has 2 items, not 4 billion. Delve was reading old bytes left in the memory
reserved for `tests`. After the statement finished, the same variable read `len:2, cap:2`.

**What to do:** put the breakpoint on a line after the full statement, such as
`for _, tt := range tests {`. If you see a huge length or `unreadable`, first check
whether the variable has been assigned yet.

## Where to pause in a table test

Pause where the result is compared with the expectation, such as
`if rec.Code != tt.wantStatus {`. Both values exist there. Check `tt.name` first, so you
know which case you are looking at: a `503` is correct for "database down" and a bug for
"database up".

## `...` can mean "not loaded"

Delve limits how deep it reads. An error inside a slice can show as
`error(*errors.errorString) ...`. The message exists. Expand the item in the Variables
panel to load it.

- [Delve documentation](https://github.com/go-delve/delve/tree/master/Documentation)
