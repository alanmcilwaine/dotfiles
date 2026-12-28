package main

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	usage         = "usage: learn due | learn topic [name] | learn record < attempt.json | learn hook"
	hookLineRunes = 280
)

func main() {
	err := run(os.Args[1:], os.Stdin, os.Stdout, time.Now())
	if err != nil {
		fmt.Fprintln(os.Stderr, "learn:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out io.Writer, now time.Time) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	store := Store{Wiki: filepath.Join(home, "wiki")}
	err = command(store, args, in, out, now)
	if errors.Is(err, ErrNotPushed) {
		_, err = fmt.Fprintln(out, err)
	}
	return err
}

func command(store Store, args []string, in io.Reader, out io.Writer, now time.Time) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	if args[0] == "record" {
		return record(store, in, now)
	}

	attempts, err := store.Load()
	if err != nil {
		return err
	}
	switch args[0] {
	case "due":
		return printJSON(out, Due(attempts, now))
	case "topic":
		if len(args) == 1 {
			return printJSON(out, Topics(attempts))
		}
		return printJSON(out, ByTopic(attempts, args[1]))
	case "hook":
		return hook(out, attempts, now)
	default:
		return errors.New(usage)
	}
}

func record(store Store, in io.Reader, now time.Time) error {
	var a Attempt
	err := json.UnmarshalRead(in, &a, json.RejectUnknownMembers(true))
	if err != nil {
		return err
	}
	if a.At.IsZero() {
		a.At = now.Truncate(time.Second)
	}
	return store.Append(a)
}

func hook(out io.Writer, attempts []Attempt, now time.Time) error {
	due := Due(attempts, now)
	if len(due) == 0 || answeredToday(attempts, now) {
		return nil
	}
	question := []rune(strings.Join(strings.Fields(due[0].NextQuestion), " "))
	if len(question) > hookLineRunes {
		question = append(question[:hookLineRunes], '…')
	}
	return printJSON(out, map[string]string{"systemMessage": string(question) + "  /learn"})
}

func printJSON(out io.Writer, value any) error {
	err := json.MarshalWrite(out, value, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out)
	return err
}
