package main

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"
)

const (
	logFile     = "learning/log.jsonl"
	pushRetries = 3
	gitTimeout  = 20 * time.Second
)

var ErrNotPushed = errors.New("saved here, but not pushed")

type Store struct {
	Wiki string
}

// Load returns every attempt, oldest first.
func (s Store) Load() ([]Attempt, error) {
	data, err := os.ReadFile(s.path())
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}

	var log []Attempt
	number := 0
	for line := range bytes.Lines(data) {
		number++
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var a Attempt
		err := json.Unmarshal(line, &a)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %w", s.path(), number, err)
		}
		log = append(log, a)
	}
	slices.SortStableFunc(log, func(a, b Attempt) int { return a.At.Compare(b.At) })
	return log, nil
}

// Append saves one attempt, then commits and pushes the log.
func (s Store) Append(a Attempt) error {
	err := a.Validate()
	if err != nil {
		return err
	}
	line, err := json.Marshal(a)
	if err != nil {
		return err
	}
	err = os.MkdirAll(filepath.Dir(s.path()), 0o750)
	if err != nil {
		return err
	}
	err = appendLine(s.path(), line)
	if err != nil {
		return err
	}
	err = s.sync(a)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrNotPushed, err)
	}
	return nil
}

func (s Store) path() string {
	return filepath.Join(s.Wiki, logFile)
}

func (s Store) sync(a Attempt) error {
	err := s.git("add", "--", logFile)
	if err != nil {
		return err
	}
	err = s.git("commit", "--quiet", "-m", "Learn: "+a.Topic+", "+a.Gap, "--", logFile)
	if err != nil {
		return err
	}
	for range pushRetries {
		err = s.git("push", "--quiet")
		if err == nil {
			return nil
		}
		pullErr := s.git("pull", "--quiet", "--no-rebase", "--no-edit")
		if pullErr != nil {
			return errors.Join(err, pullErr, s.abortMerge())
		}
	}
	return err
}

func (s Store) abortMerge() error {
	merging := s.git("rev-parse", "--quiet", "--verify", "MERGE_HEAD") == nil
	if !merging {
		return nil
	}
	return s.git("merge", "--abort")
}

func (s Store) git(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", s.Wiki}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.WaitDelay = time.Second
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git %s: %w: %s", args[0], err, bytes.TrimSpace(output))
	}
	return nil
}

func appendLine(path string, line []byte) error {
	file, err := os.OpenFile(filepath.Clean(path), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := file.Write(append(line, '\n'))
	return errors.Join(writeErr, file.Close())
}
