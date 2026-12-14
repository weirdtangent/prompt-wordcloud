---
description: "Make a word cloud image of the prompts you typed into Claude Code this year"
argument-hint: "[year] [flags, e.g. -nouns-verbs=false -vertical 0.5]"
allowed-tools: ["Bash(go version)", "Bash(go run github.com/weirdtangent/prompt-wordcloud@latest:*)", "Bash(open:*)", "Read"]
---

Make a word cloud of the prompts the user typed into Claude Code, using the `prompt-wordcloud` Go tool. Everything runs locally; never upload the transcripts, the word counts, or the image anywhere.

1. Run `go version`. If Go is missing, tell the user to install Go 1.26+ (https://go.dev/dl/) and stop.
2. Arguments: `$ARGUMENTS`. If the first argument is a four-digit year, pass it as `-year <year>`; pass any remaining arguments through as flags. With no year, the tool uses the current year.
3. Run, with `<year>` being the year in use:
   `go run github.com/weirdtangent/prompt-wordcloud@latest -out "$HOME/prompt-wordcloud-<year>.png" [flags]`
   It takes a minute or so on a large history.
4. Show the user the image (Read the PNG), then on macOS `open` it.
5. Report the prompt count and the top 10 words from the tool's output, plus the full path of the image. If the count looks low, mention that Claude Code deletes transcripts older than `cleanupPeriodDays` (30 days by default), so only that window is available unless they raised the setting.
