// Command aoc drives an Advent of Code speedrun: fetch, scaffold, run, watch, submit.
package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed template.go.tmpl
var template string

const usage = `aoc: Advent of Code speedrun helper (run from anywhere via ./aoc)

  aoc day [N]          get + open a Rex tab: nvim | watch / shell   (start here)
  aoc get [N]          scaffold dayNN/, download input + example, open puzzle
  aoc run [N] [-e] [-p P]   run on input (-e: example)
  aoc ex  [N]          run on the example
  aoc watch [N]        rerun example + input on every save
  aoc s1 [N] [answer]  submit part 1 (answer defaults to the solution's output)
  aoc s2 [N] [answer]  submit part 2
  aoc open [N]         open the puzzle page

N defaults to the latest dayNN/ (for day/get: the next one).
Session cookie: AOC_SESSION or the .session file. Year: AOC_YEAR (default 2026).
`

func main() {
	if len(os.Args) < 2 {
		fmt.Print(usage)
		return
	}
	cmd, args := os.Args[1], os.Args[2:]

	var nums []int
	var rest []string
	example, part, answer := false, 0, ""
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "-e":
			example = true
		case a == "-p" && i+1 < len(args):
			i++
			part, _ = strconv.Atoi(args[i])
		case a == "-a" && i+1 < len(args):
			i++
			answer = args[i]
		default:
			if n, err := strconv.Atoi(a); err == nil && n >= 1 && n <= 25 && len(nums) == 0 {
				nums = append(nums, n)
			} else {
				rest = append(rest, a)
			}
		}
	}
	day := func(next bool) int {
		if len(nums) > 0 {
			return nums[0]
		}
		d := latestDay()
		if next || d == 0 {
			d++
		}
		return d
	}
	if answer == "" && len(rest) > 0 {
		answer = rest[0]
	}

	var err error
	switch cmd {
	case "day", "d":
		err = cmdDay(day(true))
	case "get", "g":
		err = cmdGet(day(true), true)
	case "run", "r":
		err = runSolution(context.Background(), day(false), example, part, false)
	case "ex", "e":
		err = runExample(context.Background(), day(false))
	case "watch", "w":
		err = cmdWatch(day(false))
	case "s1", "s2":
		err = cmdSubmit(day(false), int(cmd[1]-'0'), answer)
	case "submit", "s":
		if part == 0 {
			err = fmt.Errorf("use s1 / s2, or submit -p P")
			break
		}
		err = cmdSubmit(day(false), part, answer)
	case "open", "o":
		openURL(puzzleURL(day(false)))
	default:
		fmt.Print(usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, red("error: ")+err.Error())
		os.Exit(1)
	}
}

func year() int {
	if y, err := strconv.Atoi(os.Getenv("AOC_YEAR")); err == nil {
		return y
	}
	return 2026
}

func dayDir(d int) string            { return fmt.Sprintf("day%02d", d) }
func dayFile(d int, f string) string { return filepath.Join(dayDir(d), f) }
func puzzleURL(d int) string         { return fmt.Sprintf("https://adventofcode.com/%d/day/%d", year(), d) }

func exists(p string) bool { _, err := os.Stat(p); return err == nil }

func latestDay() int {
	for d := 25; d >= 1; d-- {
		if exists(dayDir(d)) {
			return d
		}
	}
	return 0
}

// ---------- get / day ----------

func cmdGet(d int, open bool) error {
	if err := os.MkdirAll(dayDir(d), 0o755); err != nil {
		return err
	}
	main := dayFile(d, "main.go")
	if !exists(main) {
		if err := os.WriteFile(main, []byte(template), 0o644); err != nil {
			return err
		}
		fmt.Println("created", main)
	}

	if !exists(dayFile(d, "input.txt")) {
		body, err := fetch(puzzleURL(d) + "/input")
		if err != nil {
			return fmt.Errorf("input: %w", err)
		}
		if err := os.WriteFile(dayFile(d, "input.txt"), body, 0o644); err != nil {
			return err
		}
		fmt.Printf("input.txt: %d lines\n", strings.Count(string(body), "\n"))
	}

	if !exists(dayFile(d, "example.txt")) {
		if err := saveExamples(d); err != nil {
			fmt.Fprintln(os.Stderr, yellow("example: ")+err.Error())
		}
	}
	logSubmission(d, "start", strconv.FormatInt(time.Now().Unix(), 10), "", true)
	if open {
		openURL(puzzleURL(d))
	}
	return nil
}

var (
	articleRe = regexp.MustCompile(`(?s)<article[^>]*>(.*?)</article>`)
	preRe     = regexp.MustCompile(`(?s)<pre><code>(.*?)</code></pre>`)
	tagRe     = regexp.MustCompile(`<[^>]+>`)
)

// saveExamples stores the first code block of each part's description:
// example.txt for part 1, example2.txt for part 2 when it differs.
func saveExamples(d int) error {
	body, err := fetch(puzzleURL(d))
	if err != nil {
		return err
	}
	arts := articleRe.FindAllStringSubmatch(string(body), -1)
	if len(arts) == 0 {
		return fmt.Errorf("no puzzle text found (not unlocked yet?)")
	}
	var first string
	for i, a := range arts {
		m := preRe.FindStringSubmatch(a[1])
		if m == nil {
			continue
		}
		ex := strings.TrimRight(unescape(tagRe.ReplaceAllString(m[1], "")), "\n") + "\n"
		name := "example.txt"
		if i == 1 {
			if ex == first {
				continue
			}
			name = "example2.txt"
		} else {
			first = ex
		}
		if exists(dayFile(d, name)) {
			continue // never clobber an example you may have fixed by hand
		}
		if err := os.WriteFile(dayFile(d, name), []byte(ex), 0o644); err != nil {
			return err
		}
		fmt.Printf("%s: %d lines (check it's the right block!)\n", name, strings.Count(ex, "\n"))
	}
	return nil
}

func unescape(s string) string {
	return strings.NewReplacer("&lt;", "<", "&gt;", ">", "&quot;", `"`, "&#39;", "'", "&amp;", "&").Replace(s)
}

// cmdDay fetches the day and lays out a Rex tab: editor left, watcher top right, shell bottom right.
func cmdDay(d int) error {
	if err := cmdGet(d, true); err != nil {
		return err
	}
	if _, err := exec.LookPath("rex"); err != nil || os.Getenv("REX_BLOCK") == "" {
		fmt.Println(yellow("not inside a Rex terminal, skipping layout"))
		return nil
	}
	root, _ := os.Getwd()
	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = "nvim"
	}
	out, err := exec.Command("rex", "window", "new", fmt.Sprintf("Day %d", d), "-c", root, "--json", "--",
		editor, dayFile(d, "main.go")).Output()
	if err != nil {
		return fmt.Errorf("rex window new: %w", err)
	}
	ed := firstBlockID(out)
	out, err = exec.Command("rex", "split", "-b", ed, "--split=right", "--ratio", "40", "--label", "watch",
		"--focus=false", "-c", root, "--json", "--", "./aoc", "watch", strconv.Itoa(d)).Output()
	if err != nil {
		return fmt.Errorf("rex split: %w", err)
	}
	// split returns the original block too; the new one is block_ids[0].
	watch := firstBlockID(out)
	if err := exec.Command("rex", "split", "-b", watch, "--split=below", "--ratio", "30", "--label", "submit",
		"--focus=false", "-c", root).Run(); err != nil {
		return fmt.Errorf("rex split: %w", err)
	}
	return nil
}

var blockRe = regexp.MustCompile(`"block_ids"\s*:\s*\[\s*"([^"]+)"`)

func firstBlockID(js []byte) string {
	if m := blockRe.FindSubmatch(js); m != nil {
		return string(m[1])
	}
	return ""
}

func openURL(u string) {
	if err := exec.Command("rex", "open", u).Run(); err != nil {
		_ = exec.Command("open", u).Run()
	}
}

// ---------- run ----------

// lastOut holds the stdout of the last captured run, so submit can parse it.
var lastOut string

func runSolution(ctx context.Context, d int, example bool, part int, capture bool) error {
	input := "input.txt"
	if example {
		input = "example.txt"
		if part == 2 && exists(dayFile(d, "example2.txt")) {
			input = "example2.txt"
		}
	}
	return runOn(ctx, d, input, part, capture)
}

func binPath(d int) string { return filepath.Join("bin", dayDir(d)) }

// build compiles dayNN to bin/dayNN. Running the binary directly (not go run)
// means killing it really stops it.
func build(ctx context.Context, d int) error {
	if !exists(dayDir(d)) {
		return fmt.Errorf("%s does not exist, run: aoc get %d", dayDir(d), d)
	}
	c := exec.CommandContext(ctx, "go", "build", "-o", binPath(d), "./"+dayDir(d))
	c.Stdout, c.Stderr = os.Stderr, os.Stderr
	return c.Run()
}

func runOn(ctx context.Context, d int, input string, part int, capture bool) error {
	if err := build(ctx, d); err != nil {
		return err
	}
	b, err := os.ReadFile(dayFile(d, input))
	if err != nil {
		return fmt.Errorf("%s missing", dayFile(d, input))
	}
	fmt.Fprintln(os.Stderr, dim(fmt.Sprintf("%s, %d lines", input, strings.Count(strings.TrimRight(string(b), "\n"), "\n")+1)))

	var args []string
	if part != 0 {
		args = append(args, "-p", strconv.Itoa(part))
	}
	args = append(args, dayFile(d, input))
	c := exec.CommandContext(ctx, binPath(d), args...)
	c.Stderr = os.Stderr
	if capture {
		out, err := c.Output()
		lastOut = string(out)
		fmt.Print(lastOut)
		return err
	}
	c.Stdout = os.Stdout
	return c.Run()
}

const exampleTimeout = 5 * time.Second

func runExample(ctx context.Context, d int) error {
	fmt.Println(cyan("── example ──"))
	ctx, cancel := context.WithTimeout(ctx, exampleTimeout)
	defer cancel()
	var err error
	if exists(dayFile(d, "example2.txt")) {
		if err = runOn(ctx, d, "example.txt", 1, false); err == nil {
			err = runOn(ctx, d, "example2.txt", 2, false)
		}
	} else {
		err = runOn(ctx, d, "example.txt", 0, false)
	}
	if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("example took over %s: infinite loop, or a wrong example.txt?", exampleTimeout)
	}
	return err
}

// cmdWatch reruns example + input whenever a file in dayNN/ changes.
// A save while a run is still going kills that run and starts over.
func cmdWatch(d int) error {
	var last time.Time
	cancel := context.CancelFunc(func() {})
	done := make(chan struct{})
	close(done)
	for {
		newest := time.Time{}
		entries, _ := os.ReadDir(dayDir(d))
		for _, e := range entries {
			if info, err := e.Info(); err == nil && info.ModTime().After(newest) && !strings.HasPrefix(e.Name(), ".") {
				newest = info.ModTime()
			}
		}
		if newest.After(last) {
			last = newest
			cancel()
			<-done
			var ctx context.Context
			ctx, cancel = context.WithCancel(context.Background())
			done = make(chan struct{})
			go func() {
				defer close(done)
				watchRun(ctx, d)
			}()
		}
		time.Sleep(300 * time.Millisecond)
	}
}

func watchRun(ctx context.Context, d int) {
	fmt.Print("\033[H\033[2J")
	fmt.Printf("%s  %s\n", cyan(fmt.Sprintf("day %d", d)), time.Now().Format("15:04:05"))
	if err := runExample(ctx, d); err != nil {
		if ctx.Err() == nil {
			fmt.Println(red(err.Error()))
		}
		return
	}
	fmt.Println(cyan("── input ──"))
	start := time.Now()
	if err := runSolution(ctx, d, false, 0, false); err != nil || ctx.Err() != nil {
		return
	}
	fmt.Println(dim(fmt.Sprintf("input ran in %s", time.Since(start).Round(time.Millisecond))))
	if t := elapsed(d); t != "" {
		fmt.Println(dim("day elapsed " + t))
	}
}

// ---------- submit ----------

func cmdSubmit(d, part int, answer string) error {
	if answer == "" {
		if err := runSolution(context.Background(), d, false, part, true); err != nil {
			return err
		}
		m := regexp.MustCompile(fmt.Sprintf(`(?m)^part%d: (.*)$`, part)).FindStringSubmatch(lastOut)
		if m == nil {
			return fmt.Errorf("part%d printed no answer", part)
		}
		answer = strings.TrimSpace(m[1])
	}
	if answer == "" || answer == "0" {
		fmt.Println(yellow("answer is " + strconv.Quote(answer) + ", submitting anyway"))
	}

	if v, ok := previousVerdict(d, part, answer); ok {
		return fmt.Errorf("already submitted %q for part %d: %s", answer, part, v)
	}

	fmt.Printf("submitting day %d part %d: %s\n", d, part, bold(answer))
	body, err := post(puzzleURL(d)+"/answer", fmt.Sprintf("level=%d&answer=%s", part, urlEscape(answer)))
	if err != nil {
		return err
	}
	msg := string(body)
	if m := articleRe.FindStringSubmatch(msg); m != nil {
		msg = m[1]
	}
	msg = strings.Join(strings.Fields(unescape(tagRe.ReplaceAllString(msg, ""))), " ")

	switch {
	case strings.Contains(msg, "That's the right answer"):
		logSubmission(d, strconv.Itoa(part), answer, "correct", false)
		fmt.Println(green("★ correct!") + "  " + dim(elapsed(d)))
		if part == 1 {
			if !exists(dayFile(d, "example2.txt")) {
				_ = saveExamples(d)
			}
			openURL(puzzleURL(d) + "#part2")
		}
	case strings.Contains(msg, "not the right answer"):
		hint := "wrong"
		if strings.Contains(msg, "too high") {
			hint = "wrong (too high)"
		} else if strings.Contains(msg, "too low") {
			hint = "wrong (too low)"
		}
		logSubmission(d, strconv.Itoa(part), answer, hint, false)
		fmt.Println(red("✗ " + hint))
		if w := regexp.MustCompile(`wait (.*?) before`).FindStringSubmatch(msg); w != nil {
			fmt.Println(dim("wait " + w[1]))
		}
	case strings.Contains(msg, "answer too recently"):
		fmt.Println(yellow("rate limited: ") + msg)
	case strings.Contains(msg, "right level"):
		fmt.Println(yellow("already solved, or part 1 is still open"))
	default:
		fmt.Println(msg)
	}
	return nil
}

func urlEscape(s string) string {
	var b strings.Builder
	for _, c := range []byte(s) {
		if c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-' || c == '.' {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

// .submissions holds one tab-separated line per event: part, answer, verdict.
func logSubmission(d int, part, answer, verdict string, onlyIfMissing bool) {
	p := dayFile(d, ".submissions")
	if onlyIfMissing {
		if b, err := os.ReadFile(p); err == nil && strings.Contains(string(b), part+"\t") {
			return
		}
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintf(f, "%s\t%s\t%s\n", part, answer, verdict)
}

func readSubmissions(d int) [][]string {
	b, _ := os.ReadFile(dayFile(d, ".submissions"))
	var out [][]string
	for _, l := range strings.Split(strings.TrimSpace(string(b)), "\n") {
		if f := strings.Split(l, "\t"); len(f) == 3 {
			out = append(out, f)
		}
	}
	return out
}

func previousVerdict(d, part int, answer string) (string, bool) {
	for _, f := range readSubmissions(d) {
		if f[0] == strconv.Itoa(part) && f[1] == answer {
			return f[2], true
		}
	}
	return "", false
}

func elapsed(d int) string {
	for _, f := range readSubmissions(d) {
		if f[0] == "start" {
			if t, err := strconv.ParseInt(f[1], 10, 64); err == nil {
				return time.Since(time.Unix(t, 0)).Round(time.Second).String()
			}
		}
	}
	return ""
}

// ---------- colors ----------

func color(code string) func(string) string {
	return func(s string) string { return "\033[" + code + "m" + s + "\033[0m" }
}

var (
	red    = color("31")
	green  = color("1;32")
	yellow = color("33")
	cyan   = color("36")
	bold   = color("1")
	dim    = color("2")
)
