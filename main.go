package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"chess-rules/internal/fen"
	"chess-rules/internal/moves"
)

func fail(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func reorderFlags(args []string) []string {
	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" && a != "--" {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		pos = append(pos, a)
	}
	return append(flags, pos...)
}

func parsePos(s string) *fen.Position {
	p, err := fen.Parse(s)
	fail(err)
	return p
}

func cmdMoves(args []string) {
	fs := flag.NewFlagSet("moves", flag.ExitOnError)
	fail(fs.Parse(args))
	if fs.NArg() != 2 {
		fmt.Fprintln(os.Stderr, "usage: chess-rules moves <fen> <square>")
		os.Exit(2)
	}
	p := parsePos(fs.Arg(0))
	from, err := fen.ParseSquare(fs.Arg(1))
	fail(err)
	legal, err := moves.LegalMoves(p, from)
	fail(err)
	if len(legal) == 0 {
		fmt.Println("(no legal moves)")
		return
	}
	for _, m := range legal {
		fmt.Println(m)
	}
}

func cmdApply(args []string) {
	fs := flag.NewFlagSet("apply", flag.ExitOnError)
	fail(fs.Parse(args))
	if fs.NArg() != 3 {
		fmt.Fprintln(os.Stderr, "usage: chess-rules apply <fen> <from> <to>")
		os.Exit(2)
	}
	p := parsePos(fs.Arg(0))
	next, err := moves.ApplyMove(p, fs.Arg(1), fs.Arg(2))
	fail(err)
	fmt.Println(next.FEN())
}

func cmdCheck(args []string) {
	fs := flag.NewFlagSet("check", flag.ExitOnError)
	fail(fs.Parse(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: chess-rules check <fen>")
		os.Exit(2)
	}
	p := parsePos(fs.Arg(0))
	if moves.InCheck(p, p.ToMove) {
		fmt.Printf("%s is in check\n", p.ToMove)
	} else {
		fmt.Printf("%s is not in check\n", p.ToMove)
	}
}

func cmdFEN(args []string) {
	fs := flag.NewFlagSet("fen", flag.ExitOnError)
	fail(fs.Parse(args))
	if fs.NArg() != 1 {
		fmt.Fprintln(os.Stderr, "usage: chess-rules fen <fen>")
		os.Exit(2)
	}
	p := parsePos(fs.Arg(0))
	fmt.Println(p.FEN())
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage: chess-rules <command> [flags] <args>

commands:
  moves <fen> <square>      list legal moves from a square
  apply <fen> <from> <to>   play a move, print the new FEN
  check <fen>               report whether the side to move is in check
  fen <fen>                 validate and normalize a FEN`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := reorderFlags(os.Args[2:])
	switch cmd {
	case "moves":
		cmdMoves(args)
	case "apply":
		cmdApply(args)
	case "check":
		cmdCheck(args)
	case "fen":
		cmdFEN(args)
	case "help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n", cmd)
		usage()
		os.Exit(2)
	}
}
