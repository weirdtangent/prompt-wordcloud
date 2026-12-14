# prompt-wordcloud

A word cloud of the prompts you typed into [Claude Code](https://claude.com/claude-code) this year.

It reads the transcripts Claude Code keeps on your machine (`~/.claude/projects/**/*.jsonl`) and writes a PNG. Nothing leaves your machine.

## Run it

As a Claude Code plugin:

```
/plugin marketplace add weirdtangent/prompt-wordcloud
/plugin install prompt-wordcloud@prompt-wordcloud
/prompt-wordcloud
```

Or directly (Go 1.26+):

```
go run github.com/weirdtangent/prompt-wordcloud@latest -out ~/prompt-wordcloud.png
```

## What counts

Only prompts you typed yourself. Left out: subagent and headless (`claude -p`) sessions, messages from other Claude sessions, scheduled runs, accepted prompt suggestions, task notifications, slash-command output (the arguments you typed are kept), pasted blocks, code, URLs and file paths. Prompts over 1,000 characters are skipped because they are mostly pasted logs, and a prompt repeated verbatim (such as a `/loop`) counts once.

Words are tagged by part of speech within each prompt, and only nouns and verbs are kept. Plurals fold into their singular when both appear; verb tenses stay separate. A word's size is proportional to its count.

Claude Code deletes transcripts older than `cleanupPeriodDays` (30 days by default), so the cloud covers only the history you still have.

## Flags

| Flag | Default | |
|---|---|---|
| `-year` | current year | year to include |
| `-out` | `prompts-wordcloud.png` | output PNG |
| `-top` | 250 | words to draw |
| `-nouns-verbs` | true | keep only nouns and verbs |
| `-vertical` | 0.35 | share of words rotated 90° or 270° |
| `-maxlen` | 1000 | skip longer prompts |
| `-font` | embedded Go Bold | path to a TTF font |
| `-root` | `~/.claude/projects` | transcript directory |

The embedded Go Bold font is distributed under the Go font license (BSD-style), via `golang.org/x/image`.
