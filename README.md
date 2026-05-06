# tasker

Query tasks across a directory of markdown files. Tasks live where your
thoughts are, inside your notes, not in a separate app.

## Why

Many task managers want you to capture tasks in one place, but that destroys
context. A todo written inside your book notes knows what chapter, what
idea, what moment it came from. `Tasker` finds your tasks without having
to leave the comfort of your editor or notes context.

## Task Format

Standard markdown checkboxes with optional inline metadata:

    - [ ] Buy milk
    - [x] Read chapter 4 [completed: 2026-05-01] +book
    - [ ] Submit report [due: 2026-05-10] [created: 2026-05-01] +work

| Syntax                  | Meaning          |
|-------------------------|------------------|
| `- [ ]`                 | Open task        |
| `- [x]`                 | Done task        |
| `[due: YYYY-MM-DD]`     | Due date         |
| `[created: YYYY-MM-DD]` | Creation date    |
| `[completed: YYYY-MM-DD]`| Completion date |
| `+tag`                  | Tag              |

## Usage

    $ tasker                              # all open tasks in cwd
    $ tasker +book                        # tasks tagged "book"
    $ tasker -work                        # exclude tag "work"
    $ tasker +book +work                  # both tags (AND)
    $ tasker due:today                    # due today
    $ tasker due:tomorrow
    $ tasker due:this-week
    $ tasker overdue                      # past due, still open
    $ tasker due:2026-05-10               # exact date
    $ tasker due:before:2026-08-01        # date range
    $ tasker created:after:2026-02-01
    $ tasker status:done                  # filter by status
    $ tasker status:todo or status:done   # OR conditions
    $ tasker sort:due                     # sort by due date (desc by default)
    $ tasker sort:due:asc
    $ tasker sort:file                    # sort by file (walk order)
    $ tasker --dir ~/notes/               # search a different directory

Output is in `file:line: content` format, compatible with vim quickfix, Emacs M-x compile,
grep, and any tool that understands that convention.

## Neovim Plugin

`tasker.nvim` displays results in the quickfix list so you can jump
directly to tasks in your notes.

    :Tasker                  " all open tasks
    :Tasker +book due:today  " filtered

Press `r` in the quickfix window to rerun the query.

<!-- See `tasker.nvim/` for installation instructions. -->

## Install

```
go install github.com/msaher/tasker/cmd/tasker@latest
```
