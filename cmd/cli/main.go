// Command cli is the admin CLI: dry-run inventory checks + force
// password resets. Not exposed to customers.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/ZB-io/roost-sample-alcohol-api/internal/auth"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/compliance"
	"github.com/ZB-io/roost-sample-alcohol-api/internal/user"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stdout, nil))

	cmd := ""
	if len(os.Args) >= 2 {
		cmd = os.Args[1]
	}

	switch cmd {
	case "check-age":
		runCheckAge(log)
	case "hash-password":
		runHashPassword(log)
	case "help", "":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		printUsage()
		os.Exit(2)
	}
}

func runCheckAge(log *slog.Logger) {
	fs := flag.NewFlagSet("check-age", flag.ExitOnError)
	dobRaw := fs.String("dob", "", "date of birth (YYYY-MM-DD)")
	_ = fs.Parse(os.Args[2:])
	dob, err := time.Parse("2006-01-02", *dobRaw)
	if err != nil {
		log.Error("invalid --dob", "err", err)
		os.Exit(1)
	}
	g := compliance.NewAgeGate(nil)
	if err := g.Check(dob); err != nil {
		fmt.Println("FAIL:", err)
		os.Exit(1)
	}
	fmt.Println("OK: passes age gate")
	_ = context.Background()
	_ = user.User{}
}

func runHashPassword(log *slog.Logger) {
	fs := flag.NewFlagSet("hash-password", flag.ExitOnError)
	pw := fs.String("password", "", "password to hash")
	_ = fs.Parse(os.Args[2:])
	if *pw == "" {
		log.Error("--password required")
		os.Exit(1)
	}
	h, err := auth.HashPassword(*pw)
	if err != nil {
		log.Error("hash failed", "err", err)
		os.Exit(1)
	}
	fmt.Println(h)
}

func printUsage() {
	fmt.Fprintln(os.Stderr, "usage: cli <check-age|hash-password> [flags]")
}
