package harness

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

// scriptRepo is a scratch repository for the skills' scripts, which read
// what git has committed. Days are counted in UTC, in git and Python alike,
// so a run near midnight cannot split the day between them.
type scriptRepo struct {
	// dir is the repository's root with symbolic links resolved, as git
	// reports it.
	dir string
	env []string
}

func newScriptRepo(t *testing.T) scriptRepo {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	r := scriptRepo{
		dir: root,
		// As git's own test suite runs git: no system or global
		// configuration, and a fixed identity.
		env: environ(t,
			"TZ=UTC",
			"GIT_CONFIG_NOSYSTEM=1",
			"GIT_AUTHOR_NAME=harness",
			"GIT_AUTHOR_EMAIL=harness@example.com",
			"GIT_COMMITTER_NAME=harness",
			"GIT_COMMITTER_EMAIL=harness@example.com",
		),
	}
	r.git(t, nil, "init", "--quiet", "--initial-branch=main")
	return r
}

// day returns the date n days before today, in UTC, as the scripts write it.
func day(n int) string {
	return time.Now().UTC().AddDate(0, 0, -n).Format(time.DateOnly)
}

var daysAgo = regexp.MustCompile(`\{(\d+)\}`)

// dated replaces each {N} in s with the date N days before today.
func dated(s string) string {
	return daysAgo.ReplaceAllStringFunc(s, func(m string) string {
		n, _ := strconv.Atoi(m[1 : len(m)-1]) // The pattern admits only digits.
		return day(n)
	})
}

// git runs git in the repository with extra in its environment; a failure
// fails the test.
func (r scriptRepo) git(t *testing.T, extra []string, args ...string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = r.dir
	cmd.Env = append(slices.Clone(r.env), extra...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

// write writes content to name, a path from the repository's root.
func (r scriptRepo) write(t *testing.T, name, content string) {
	t.Helper()
	writeFile(t, filepath.Join(r.dir, name), content, 0o600)
}

// commit commits each named file as it stands, dated daysAgo days before
// today.
func (r scriptRepo) commit(t *testing.T, daysAgo int, names ...string) {
	t.Helper()
	date := "GIT_AUTHOR_DATE=" + day(daysAgo) + "T12:00:00Z"
	r.git(t, nil, append([]string{"add", "--"}, names...)...)
	r.git(t, []string{date, strings.Replace(date, "AUTHOR", "COMMITTER", 1)}, "commit", "--quiet", "--message=feat: add")
}

// solve commits both solution files of the problem in dir, a directory under
// problems/, dated daysAgo days before today.
func (r scriptRepo) solve(t *testing.T, dir string, daysAgo int) {
	t.Helper()
	names := []string{"problems/" + dir + "/solution.go", "problems/" + dir + "/solution.py"}
	for _, name := range names {
		r.write(t, name, "\n")
	}
	r.commit(t, daysAgo, names...)
}

// run runs the skill script at script, a path from the repository's root,
// with args, as its skill does: with python3, from the repository's root.
// It returns the script's result and its standard output.
func (r scriptRepo) run(t *testing.T, script string, args ...string) (result, string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "python3", append([]string{repoPath(t, script)}, args...)...)
	cmd.Dir = r.dir
	cmd.Env = r.env
	var stdout strings.Builder
	cmd.Stdout = &stdout
	res := runScript(t, cmd)
	return res, stdout.String()
}

const schedule = ".claude/skills/recall/scripts/schedule.py"

// scheduleOutput is what `schedule.py due` prints.
type scheduleOutput struct {
	Today         string `json:"today"`
	RecalledToday int    `json:"recalled_today"`
	Backlog       int    `json:"backlog"`
	Due           []struct {
		Number    string `json:"number"`
		Directory string `json:"directory"`
		Draft     string `json:"draft"`
	} `json:"due"`
}

// due runs `schedule.py due` and decodes what it prints. It returns an error
// if the script fails or its output is not today's schedule.
func (r scriptRepo) due(t *testing.T) (scheduleOutput, error) {
	t.Helper()
	res, out := r.run(t, schedule, "due")
	if res.status != 0 {
		return scheduleOutput{}, fmt.Errorf("exit %d, %q; want exit 0", res.status, res.stderr)
	}
	var s scheduleOutput
	if err := json.Unmarshal([]byte(out), &s); err != nil {
		return scheduleOutput{}, fmt.Errorf("printed %q: %v", out, err)
	}
	if s.Today != day(0) {
		return scheduleOutput{}, fmt.Errorf("today = %s; want %s (did the day change during the test?)", s.Today, day(0))
	}
	return s, nil
}

// TestScheduleDue guards the 3, 7 and 21 day schedule: a problem is due once
// its stage's interval has passed since it was last written, a pass moves
// it a stage on and a reset back to the first, it leaves the schedule after
// the last stage, and one recalled today is not due again.
func TestScheduleDue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// age is how many days ago the solution was committed.
		age int
		// log holds lines of .recall/log, with {N} for N days ago.
		log     []string
		wantDue bool
	}{
		{"too_new", 2, nil, false},
		{"first_stage", 3, nil, true},
		{"second_stage_waits", 10, []string{"{5} 0217 pass"}, false},
		{"second_stage", 10, []string{"{7} 0217 pass"}, true},
		{"third_stage_waits", 40, []string{"{30} 0217 pass", "{15} 0217 pass"}, false},
		{"third_stage", 40, []string{"{30} 0217 pass", "{21} 0217 pass"}, true},
		{"reset_waits", 10, []string{"{9} 0217 pass", "{2} 0217 reset"}, false},
		{"reset", 10, []string{"{9} 0217 pass", "{3} 0217 reset"}, true},
		{"finished", 90, []string{"{80} 0217 pass", "{70} 0217 pass", "{40} 0217 pass"}, false},
		{"recalled_today", 3, []string{"{0} 0217 reset"}, false},
		{"other_problem", 3, []string{"{3} 0001 pass"}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScriptRepo(t)
			r.solve(t, "0217-contains-duplicate", tt.age)
			if tt.log != nil {
				r.write(t, ".recall/log", dated(strings.Join(tt.log, "\n")+"\n"))
			}
			s, err := r.due(t)
			if err != nil {
				t.Fatalf("schedule.py due: %v", err)
			}
			if got := len(s.Due) == 1; got != tt.wantDue {
				t.Errorf("schedule.py due after %q, committed %d days ago = due %v; want due %v", tt.log, tt.age, s.Due, tt.wantDue)
			}
		})
	}
}

// TestScheduleDailyLimit guards the order and the limit: the most overdue
// come first, and a day holds at most five recalls, counting those already
// done, while the backlog still counts every problem due.
func TestScheduleDailyLimit(t *testing.T) {
	t.Parallel()
	r := newScriptRepo(t)
	for i, age := range []int{3, 4, 5, 6, 7, 8} {
		r.solve(t, fmt.Sprintf("%04d-p", i+1), age)
	}
	r.solve(t, "0007-p", 3)
	r.write(t, ".recall/log", day(0)+" 0007 reset\n")

	s, err := r.due(t)
	if err != nil {
		t.Fatalf("schedule.py due: %v", err)
	}
	var got []string
	for _, p := range s.Due {
		got = append(got, p.Number)
	}
	want := []string{"0006", "0005", "0004", "0003"}
	if !slices.Equal(got, want) || s.Backlog != 6 || s.RecalledToday != 1 {
		t.Errorf("schedule.py due = due %q, backlog %d, recalled today %d; want due %q, backlog 6, recalled today 1",
			got, s.Backlog, s.RecalledToday, want)
	}
	if len(s.Due) > 0 {
		if p := s.Due[0]; p.Directory != "problems/0006-p" || p.Draft != ".recall/0006-p" {
			t.Errorf("schedule.py due: first = directory %q, draft %q; want problems/0006-p, .recall/0006-p", p.Directory, p.Draft)
		}
	}
}

// TestScheduleLog guards the log, the schedule's only state: a recall is
// appended with today's date and a padded number, and a problem with no
// committed solution, or a log line the script cannot read, is refused.
func TestScheduleLog(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		log     string
		args    []string
		wantLog string
		// wantErr is the reason a refusal gives, or empty for success.
		wantErr string
	}{
		{"appends", "", []string{"log", "217", "pass"}, "{0} 0217 pass\n", ""},
		{"after_others", "{3} 0217 reset\n", []string{"log", "0217", "reset"}, "{3} 0217 reset\n{0} 0217 reset\n", ""},
		{"unsolved", "", []string{"log", "1", "pass"}, "", "0001 has no committed solution"},
		{"unreadable", "{1} 0217\n", []string{"due"}, "{1} 0217\n", "cannot read"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScriptRepo(t)
			r.solve(t, "0217-contains-duplicate", 3)
			if tt.log != "" {
				r.write(t, ".recall/log", dated(tt.log))
			}
			res, _ := r.run(t, schedule, tt.args...)
			if tt.wantErr == "" && res.status != 0 {
				t.Errorf("schedule.py %s = exit %d, %q; want exit 0", strings.Join(tt.args, " "), res.status, res.stderr)
			}
			if tt.wantErr != "" && (res.status == 0 || !strings.Contains(res.stderr, tt.wantErr)) {
				t.Errorf("schedule.py %s = exit %d, %q; want a refusal with %q", strings.Join(tt.args, " "), res.status, res.stderr, tt.wantErr)
			}
			got := strings.Join(readLines(t, filepath.Join(r.dir, ".recall", "log")), "\n")
			if want := strings.TrimSuffix(dated(tt.wantLog), "\n"); got != want {
				t.Errorf("schedule.py %s: .recall/log = %q; want %q", strings.Join(tt.args, " "), got, want)
			}
		})
	}
}

const nextScript = ".claude/skills/next/scripts/leetcode.py"

// nextList is a study list in the repository's layout: a solved problem, a
// Premium one, and two unsolved.
const nextList = `# NeetCode 250

## Arrays & Hashing

| #   | Problem                                                                                       | Difficulty | Go  | Python |
| --- | --------------------------------------------------------------------------------------------- | ---------- | --- | ------ |
| 1   | [1929. Concatenation of Array](https://leetcode.com/problems/concatenation-of-array/)         | Easy       |     |        |
| 2   | [271. Encode and Decode Strings](https://leetcode.com/problems/encode-and-decode-strings/) 🔒 | Medium     |     |        |
| 3   | [217. Contains Duplicate](https://leetcode.com/problems/contains-duplicate/)                  | Easy       |     |        |
| 4   | [1. Two Sum](https://leetcode.com/problems/two-sum/)                                          | Easy       |     |        |
`

// TestNextFindsTheProblem guards how /next picks the row: top to bottom,
// skipping a problem whose two files are committed and one the list marks
// Premium, or, given a number, that problem's row wherever it is, and never a
// problem outside the list, whose cell /done could not fill. It stops,
// without fetching anything, at a problem whose directory already exists.
// What it makes of LeetCode's reply is TestNextReadsTheReply's to check.
func TestNextFindsTheProblem(t *testing.T) {
	t.Parallel()
	solved1929 := []string{"problems/1929-concatenation-of-array/solution.go", "problems/1929-concatenation-of-array/solution.py"}
	tests := []struct {
		name      string
		number    string
		committed []string
		begun     string
		want      map[string]any
	}{
		{
			"half_committed",
			"",
			[]string{"problems/1929-concatenation-of-array/solution.go"},
			"",
			map[string]any{"status": "in_progress", "number": "1929", "directory": "problems/1929-concatenation-of-array"},
		},
		{
			"skips_solved_and_premium",
			"",
			solved1929,
			"problems/0217-contains-duplicate/solution.go",
			map[string]any{"status": "in_progress", "number": "0217", "title": "Contains Duplicate", "difficulty": "Easy", "url": "https://leetcode.com/problems/contains-duplicate/"},
		},
		{
			"finished",
			"",
			[]string{
				"problems/1929-concatenation-of-array/solution.go", "problems/1929-concatenation-of-array/solution.py",
				"problems/0217-contains-duplicate/solution.go", "problems/0217-contains-duplicate/solution.py",
				"problems/0001-two-sum/solution.go", "problems/0001-two-sum/solution.py",
			},
			"",
			map[string]any{"status": "finished"},
		},
		{"numbered", "1", solved1929, "problems/0001-two-sum/solution.go", map[string]any{"status": "in_progress", "number": "0001"}},
		{"numbered_padded", "0001", solved1929, "problems/0001-two-sum/solution.go", map[string]any{"status": "in_progress", "number": "0001"}},
		{"numbered_solved", "1929", solved1929, "", map[string]any{"status": "solved", "number": "1929"}},
		{"numbered_locked", "271", nil, "", map[string]any{"status": "locked", "number": "0271"}},
		{"not_in_list", "70", nil, "", map[string]any{"status": "not_in_list", "number": "0070"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScriptRepo(t)
			r.write(t, "lists/neetcode-250.md", nextList)
			for _, name := range tt.committed {
				r.write(t, name, "package leetcode\n")
			}
			r.commit(t, 1, append([]string{"lists/neetcode-250.md"}, tt.committed...)...)
			if tt.begun != "" {
				r.write(t, tt.begun, "package leetcode\n")
			}
			args := []string{"lists/neetcode-250.md"}
			if tt.number != "" {
				args = append(args, tt.number)
			}
			res, out := r.run(t, nextScript, args...)
			if res.status != 0 {
				t.Fatalf("leetcode.py %s = exit %d, %q; want exit 0", strings.Join(args, " "), res.status, res.stderr)
			}
			var got map[string]any
			if err := json.Unmarshal([]byte(out), &got); err != nil {
				t.Fatalf("leetcode.py printed %q: %v", out, err)
			}
			for k, want := range tt.want {
				if got[k] != want {
					t.Errorf("leetcode.py %s: %s = %v; want %v (output %s)", strings.Join(args, " "), k, got[k], want, out)
				}
			}
		})
	}
}

// withReply runs the script named by its first argument with the other
// arguments, and answers each request the script sends with the reply named
// second, so that no test needs leetcode.com.
const withReply = `
import io, runpy, sys, urllib.request
script, reply, *args = sys.argv[1:]
urllib.request.urlopen = lambda *_, **__: io.BytesIO(reply.encode())
sys.argv = [script, *args]
runpy.run_path(script, run_name="__main__")
`

// TestNextReadsTheReply guards what /next makes of LeetCode's reply: the two
// stubs it writes from, or the news that the problem is Premium; and a refusal
// that shows the reply when LeetCode changes its form, where a guess would put
// a wrong stub in the solution.
func TestNextReadsTheReply(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		reply      string
		wantStatus int
		want       string // In the output, or in the error if refused.
	}{
		{
			"stubs",
			`{"data":{"question":{"isPaidOnly":false,"codeSnippets":[{"langSlug":"golang","code":"func f"},{"langSlug":"python3","code":"class S"},{"langSlug":"java","code":"int f"}]}}}`,
			0,
			`"snippets":{"golang":"func f","python3":"class S"}`,
		},
		{"premium", `{"data":{"question":{"isPaidOnly":true,"codeSnippets":null}}}`, 0, `"status":"premium"`},
		{"unknown_slug", `{"data":{"question":null}}`, 1, "LeetCode has no problem with the slug 'concatenation-of-array'"},
		{"stub_without_code", `{"data":{"question":{"isPaidOnly":false,"codeSnippets":[{"langSlug":"golang"}]}}}`, 1, "cannot read LeetCode's stub {'langSlug': 'golang'}"},
		{"no_stubs", `{"data":{"question":{"isPaidOnly":false,"codeSnippets":null}}}`, 1, "cannot read LeetCode's reply"},
		{"error_reply", `{"errors":[{"message":"rate limited"}]}`, 1, "cannot read LeetCode's reply {'errors': [{'message': 'rate limited'}]}"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			r := newScriptRepo(t)
			r.write(t, "lists/neetcode-250.md", nextList)
			r.commit(t, 1, "lists/neetcode-250.md")
			cmd := exec.CommandContext(t.Context(), "python3", "-c", withReply, repoPath(t, nextScript), tt.reply, "lists/neetcode-250.md")
			cmd.Dir = r.dir
			cmd.Env = r.env
			var stdout strings.Builder
			cmd.Stdout = &stdout
			res := runScript(t, cmd)
			got := res.stderr
			if tt.wantStatus == 0 {
				var compact bytes.Buffer
				if err := json.Compact(&compact, []byte(stdout.String())); err != nil {
					t.Fatalf("leetcode.py on reply %s printed %q: %v", tt.reply, stdout.String(), err)
				}
				got = compact.String()
			}
			if res.status != tt.wantStatus || !strings.Contains(got, tt.want) {
				t.Errorf("leetcode.py on reply %s = exit %d, %q; want exit %d and %q", tt.reply, res.status, got, tt.wantStatus, tt.want)
			}
		})
	}
}
