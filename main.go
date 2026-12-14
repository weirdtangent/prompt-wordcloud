// Renders a word cloud of the prompts you typed into Claude Code in a given year,
// read from the local transcripts under ~/.claude/projects.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"image/png"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jdkato/prose/v2"
)

type entry struct {
	Type         string `json:"type"`
	Timestamp    string `json:"timestamp"`
	IsMeta       bool   `json:"isMeta"`
	IsSidechain  bool   `json:"isSidechain"`
	Entrypoint   string `json:"entrypoint"`
	TurnOrigin   string `json:"turnOrigin"`
	PromptSource string `json:"promptSource"`
	Origin       *struct {
		Kind string `json:"kind"`
	} `json:"origin"`
	Message struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
}

var (
	reBlocks  = regexp.MustCompile(`(?s)<system-reminder>.*?</system-reminder>|<pasted_content[^>]*>.*?</pasted_content>|` + "```.*?```")
	reArgs    = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)
	reNoise   = regexp.MustCompile("`[^`]*`|https?://\\S+|\\S+@\\S+|\\S*/\\S*")
	reWord    = regexp.MustCompile(`[a-zA-Z][a-zA-Z']*[a-zA-Z]`)
	skipStart = []string{"<", "Caveat:", "[Request interrupted", "This session is being continued", "Another Claude session sent a message"}
)

var stop = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a about above after again all also am an and any are as at be because been before
	being below between both but by can can't could did didn't do does doesn't doing don't done down during each even few
	for from get got had has have having he her here him his how i i'm if in into is isn't it it's its just know let let's
	like look make maybe me more most much my need no not now of off ok okay on once one only or other our out over own
	please really right same see she should so some something still such sure than thanks that that's the their them then
	there there's these they thing things think this those through to too under until up us use very want was way we we're
	well were what what's when where which while who whom why will with without won't would yes you you're your going gonna
	also yeah hey lets might anything already since yet per first last nothing someone everything i'd i'll dont`) {
		stop[w] = true
	}
}

// promptText returns the human-written part of a transcript entry, or "" if it isn't one.
func promptText(e entry, year string) string {
	if e.Type != "user" || e.IsMeta || e.IsSidechain || !strings.HasPrefix(e.Timestamp, year) {
		return ""
	}
	if e.Origin != nil {
		if e.Origin.Kind != "human" || e.PromptSource == "suggestion_accepted" {
			return ""
		}
	} else if e.Entrypoint != "cli" || (e.TurnOrigin != "" && e.TurnOrigin != "human") {
		// No origin: sdk-cli is scripted; turnOrigin marks peer-session messages, task notifications and scheduled runs
		return ""
	}
	var s string
	if json.Unmarshal(e.Message.Content, &s) != nil { // arrays are tool results
		return ""
	}
	if strings.Contains(s, "<command-name>") {
		m := reArgs.FindStringSubmatch(s)
		if m == nil {
			return ""
		}
		s = m[1]
	}
	s = strings.TrimSpace(reBlocks.ReplaceAllString(s, " "))
	for _, p := range skipStart {
		if strings.HasPrefix(s, p) {
			return ""
		}
	}
	return s
}

func main() {
	home, _ := os.UserHomeDir()
	root := flag.String("root", filepath.Join(home, ".claude", "projects"), "transcript root")
	year := flag.String("year", fmt.Sprint(time.Now().Year()), "year to include")
	out := flag.String("out", "prompts-wordcloud.png", "output PNG")
	font := flag.String("font", "", "TTF font file (default: embedded Go Bold)")
	top := flag.Int("top", 250, "words to draw")
	maxLen := flag.Int("maxlen", 1000, "skip longer prompts (mostly pasted logs)")
	vertical := flag.Float64("vertical", 0.35, "share of words drawn rotated 90 degrees")
	nounsVerbs := flag.Bool("nouns-verbs", true, "keep only words tagged as nouns or verbs")
	flag.Parse()

	seen := map[string]bool{}
	counts := map[string]int{}
	err := filepath.WalkDir(*root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "subagents" {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".jsonl") {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		sc.Buffer(make([]byte, 1<<20), 256<<20)
		for sc.Scan() {
			var e entry
			if json.Unmarshal(sc.Bytes(), &e) != nil {
				continue
			}
			s := promptText(e, *year)
			if s == "" || len(s) > *maxLen || seen[s] { // dedupe so /loop and re-sent prompts count once
				continue
			}
			seen[s] = true
			for _, w := range words(reNoise.ReplaceAllString(s, " "), *nounsVerbs) {
				w = strings.TrimSuffix(strings.ToLower(w), "'s")
				if len(w) >= 3 && !stop[w] && !strings.Contains(w, "'") { // contractions are all filler
					counts[w]++
				}
			}
		}
		return sc.Err()
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// Fold plurals into their singular when both appear (emails -> email); verb
	// tenses stay separate because "merge" and "merged" ask different things.
	for w, n := range counts {
		if sing := strings.TrimSuffix(w, "s"); sing != w && !strings.HasSuffix(w, "ss") && counts[sing] > 0 {
			counts[sing] += n
			delete(counts, w)
		}
	}

	ranked := make([]string, 0, len(counts))
	for w := range counts {
		ranked = append(ranked, w)
	}
	sort.Slice(ranked, func(i, j int) bool { return counts[ranked[i]] > counts[ranked[j]] })
	if len(ranked) > *top {
		ranked = ranked[:*top]
	}
	fmt.Printf("%d distinct prompts, %d distinct words\n", len(seen), len(counts))
	for _, w := range ranked[:min(40, len(ranked))] {
		fmt.Printf("%6d %s\n", counts[w], w)
	}

	img, err := render(ranked, counts, *font, *vertical)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	o, err := os.Create(*out)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer o.Close()
	if err := png.Encode(o, img); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", *out)
}

// words splits a prompt into candidate words; with nounsVerbs it tags the whole
// prompt (tagging needs sentence context) and keeps only nouns and verbs.
var tagModel *prose.Model

func words(s string, nounsVerbs bool) []string {
	if !nounsVerbs {
		return reWord.FindAllString(s, -1)
	}
	opts := []prose.DocOpt{prose.WithExtraction(false), prose.WithSegmentation(false)}
	if tagModel != nil {
		opts = append(opts, prose.UsingModel(tagModel)) // loading the model costs ~50ms; do it once
	}
	doc, err := prose.NewDocument(s, opts...)
	if err != nil {
		return nil
	}
	tagModel = doc.Model
	var out []string
	for _, t := range doc.Tokens() {
		if strings.HasPrefix(t.Tag, "NN") || strings.HasPrefix(t.Tag, "VB") {
			out = append(out, reWord.FindAllString(t.Text, -1)...) // "ABC-123", "foo--bar"
		}
	}
	return out
}
