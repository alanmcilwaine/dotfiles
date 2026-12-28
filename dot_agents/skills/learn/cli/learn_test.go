package main

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func at(day int, hour int) time.Time {
	return time.Date(2027, time.January, day, hour, 0, 0, 0, time.UTC)
}

func attempt(gap string, when time.Time, result Result) Attempt {
	return Attempt{
		At: when, Topic: "react-state", Gap: gap, Kind: conceptual,
		Question: "q", Answer: "a", Result: result, NextQuestion: "next " + gap,
	}
}

func TestDueWaitsGrowAndThenStop(t *testing.T) {
	tests := []struct {
		name   string
		log    []Attempt
		notDue time.Time
		due    time.Time
	}{
		{"miss", []Attempt{attempt("g", at(1, 23), miss)}, at(1, 23), at(2, 1)},
		{"one pass", []Attempt{attempt("g", at(1, 9), miss), attempt("g", at(2, 9), pass)}, at(4, 9), at(5, 9)},
		{"two passes", []Attempt{attempt("g", at(1, 9), miss), attempt("g", at(2, 9), pass), attempt("g", at(5, 9), pass)}, at(11, 9), at(12, 9)},
		{"miss after passes", []Attempt{attempt("g", at(1, 9), pass), attempt("g", at(4, 9), pass), attempt("g", at(11, 9), miss)}, at(11, 10), at(12, 9)},
		{"same-day pass after a miss changes nothing", []Attempt{attempt("g", at(1, 9), miss), attempt("g", at(1, 10), pass)}, at(1, 11), at(2, 9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			early := Due(tt.log, tt.notDue)
			if len(early) != 0 {
				t.Errorf("Due on %v = %v, want none", tt.notDue, early)
			}
			onTime := Due(tt.log, tt.due)
			if len(onTime) != 1 {
				t.Errorf("Due on %v = %v, want one", tt.due, onTime)
			}
		})
	}

	finished := make([]Attempt, 0, len(waitDays))
	for day := range waitDays {
		finished = append(finished, attempt("g", at(day+1, 9), pass))
	}
	got := Due(finished, at(1, 9).AddDate(5, 0, 0))
	if len(got) != 0 {
		t.Errorf("Due after the last wait = %v, want none", got)
	}
}

func TestDueUsesTheReadersDay(t *testing.T) {
	auckland := time.FixedZone("NZDT", 13*60*60)
	log := []Attempt{attempt("g", time.Date(2027, time.January, 1, 9, 0, 0, 0, time.UTC), miss)}
	got := Due(log, time.Date(2027, time.January, 2, 0, 30, 0, 0, auckland))
	if len(got) != 1 {
		t.Errorf("Due after midnight in Auckland = %v, want one", got)
	}
}

func TestDuePutsMissesInAShortSession(t *testing.T) {
	log := make([]Attempt, 0, sessionSize+1)
	log = append(log, attempt("passed", at(1, 9), pass))
	for _, gap := range []string{"a", "b", "c", "d", "e"} {
		log = append(log, attempt(gap, at(5, 9), miss))
	}
	first := Due(log, at(10, 9))
	if len(first) != sessionSize {
		t.Fatalf("Due returned %d, want %d", len(first), sessionSize)
	}
	for _, a := range first {
		if a.Gap == "passed" {
			t.Error("a passed gap took the place of a miss")
		}
	}
	second := Due(log, at(11, 9))
	if first[0].Gap == second[0].Gap {
		t.Errorf("first question is %q on both days", first[0].Gap)
	}
}

func TestValidateReportsEveryProblem(t *testing.T) {
	err := Attempt{Topic: "React State", Kind: "fact", Result: "maybe"}.Validate()
	if err == nil {
		t.Fatal("Validate accepted a bad attempt")
	}
	for _, want := range []string{"topic", "gap", "kind", "result", "question", "next_question"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("Validate error %q does not mention %s", err, want)
		}
	}
}

func TestHookIsQuietUnlessSomethingIsDue(t *testing.T) {
	var out bytes.Buffer
	log := []Attempt{attempt("g", at(1, 9), miss)}
	answered := []Attempt{log[0], attempt("other", at(2, 8), miss)}

	err := hook(&out, log, at(1, 10))
	if err != nil || out.Len() != 0 {
		t.Errorf("hook with nothing due wrote %q, err %v", out.String(), err)
	}
	err = hook(&out, answered, at(2, 9))
	if err != nil || out.Len() != 0 {
		t.Errorf("hook after an answer today wrote %q, err %v", out.String(), err)
	}
	err = hook(&out, log, at(2, 9))
	if err != nil || !strings.Contains(out.String(), `"systemMessage": "next g  /learn"`) {
		t.Errorf("hook wrote %q, err %v", out.String(), err)
	}
}

func TestRecordFromTwoMachinesKeepsBothAnswers(t *testing.T) {
	laptop, vm := twoClones(t)
	writeFile(t, filepath.Join(vm.Wiki, "article.md"), "half edited")

	recordAnswer(t, laptop, "from-laptop")
	recordAnswer(t, vm, "from-vm")
	recordAnswer(t, laptop, "from-laptop-again")

	log, err := laptop.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(log) != 3 {
		t.Errorf("laptop has %d answers, want 3", len(log))
	}
	edited := git(t, vm.Wiki, "diff", "--name-only")
	if edited != "article.md" {
		t.Errorf("edited files on the VM = %q, want article.md left alone", edited)
	}
}

func TestRecordCommitsOnlyTheLog(t *testing.T) {
	laptop, _ := twoClones(t)
	writeFile(t, filepath.Join(laptop.Wiki, "article.md"), "half edited")
	git(t, laptop.Wiki, "add", "article.md")

	recordAnswer(t, laptop, "g")

	staged := git(t, laptop.Wiki, "diff", "--cached", "--name-only")
	if staged != "article.md" {
		t.Errorf("staged files = %q, want article.md left alone", staged)
	}
}

func TestRecordOfflineStillSaves(t *testing.T) {
	laptop, _ := twoClones(t)
	git(t, laptop.Wiki, "remote", "set-url", "origin", filepath.Join(t.TempDir(), "gone"))

	err := laptop.Append(attempt("g", at(1, 9), miss))
	if !errors.Is(err, ErrNotPushed) {
		t.Errorf("Append offline = %v, want ErrNotPushed", err)
	}
	log, err := laptop.Load()
	if err != nil || len(log) != 1 {
		t.Errorf("Load = %v, %v, want one answer", log, err)
	}
}

func TestLoadNamesTheBadLine(t *testing.T) {
	store := Store{Wiki: t.TempDir()}
	writeFile(t, store.path(), "\nnot json\n")
	_, err := store.Load()
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("Load error = %v, want it to name line 2", err)
	}
}

func recordAnswer(t *testing.T, store Store, gap string) {
	t.Helper()
	input := `{"topic":"react-state","gap":"` + gap + `","kind":"conceptual","question":"q","answer":"a","result":"miss","next_question":"n"}`
	err := command(store, []string{"record"}, strings.NewReader(input), &bytes.Buffer{}, at(1, 9))
	if err != nil {
		t.Fatal(err)
	}
}

func twoClones(t *testing.T) (Store, Store) {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	for _, role := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+role+"_NAME", "Test")
		t.Setenv("GIT_"+role+"_EMAIL", "test@example.com")
	}
	root := t.TempDir()
	git(t, root, "init", "--quiet", "--bare", "--initial-branch=main", "remote.git")
	git(t, root, "clone", "--quiet", "remote.git", "laptop")
	laptop := filepath.Join(root, "laptop")
	writeFile(t, filepath.Join(laptop, ".gitattributes"), logFile+" merge=union\n")
	writeFile(t, filepath.Join(laptop, "article.md"), "finished")
	git(t, laptop, "add", ".")
	git(t, laptop, "commit", "--quiet", "-m", "start")
	git(t, laptop, "push", "--quiet", "-u", "origin", "HEAD:main")
	git(t, root, "clone", "--quiet", "remote.git", "vm")
	return Store{Wiki: laptop}, Store{Wiki: filepath.Join(root, "vm")}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o750)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, []byte(content), 0o600)
	if err != nil {
		t.Fatal(err)
	}
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	output, err := exec.CommandContext(t.Context(), "git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, output)
	}
	return strings.TrimSpace(string(output))
}
