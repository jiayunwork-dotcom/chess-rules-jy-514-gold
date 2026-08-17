package fen

import "testing"

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func TestParseStartPosition(t *testing.T) {
	p, err := Parse(startFEN)
	if err != nil {
		t.Fatal(err)
	}
	if p.ToMove != White || p.Castling != "KQkq" || p.EP != "" || p.Halfmove != 0 || p.Fullmove != 1 {
		t.Errorf("header fields wrong: %+v", p)
	}
	if got := p.At(Square{File: 4, Rank: 0}); got.Kind != 'K' || got.Color != White {
		t.Errorf("white king on e1 = %v", got)
	}
	if got := p.At(Square{File: 3, Rank: 7}); got.Kind != 'Q' || got.Color != Black {
		t.Errorf("black queen on d8 = %v", got)
	}
	if got := p.At(Square{File: 0, Rank: 3}); !got.IsEmpty() {
		t.Errorf("a4 should be empty, got %v", got)
	}
}

func TestFENRoundTrip(t *testing.T) {
	cases := []string{
		startFEN,
		"rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1",
		"4k3/8/8/8/8/8/8/4K2R w K - 0 1",
		"r3k2r/8/8/8/8/8/8/R3K2R b Qq - 5 10",
		"8/2p5/3p4/KP5r/1R3p1k/8/4P1P1/8 w - - 0 1",
	}
	for _, want := range cases {
		p, err := Parse(want)
		if err != nil {
			t.Fatalf("Parse(%q): %v", want, err)
		}
		if got := p.FEN(); got != want {
			t.Errorf("round trip:\n got  %s\n want %s", got, want)
		}
	}
}

func TestParseRejectsBadFEN(t *testing.T) {
	bad := []string{
		"",
		"too few fields",
		startFEN + " extra",
		"9/8/8/8/8/8/8/8 w - - 0 1", // rank count
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBN w KQkq - 0 1",   // rank sums to 7
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNRR w KQkq - 0 1", // rank overflows
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR x KQkq - 0 1",  // side
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQxq - 0 1",  // castling
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq z9 0 1", // ep
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR b KQkq e6 0 1", // ep rank vs side mismatch
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - -1 1", // halfmove
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 0",  // fullmove
	}
	for _, f := range bad {
		if _, err := Parse(f); err == nil {
			t.Errorf("Parse(%q) expected error", f)
		}
	}
}

func TestSquareHelpers(t *testing.T) {
	if s := (Square{File: 4, Rank: 3}).String(); s != "e4" {
		t.Errorf("String = %q, want e4", s)
	}
	sq, err := ParseSquare("a1")
	if err != nil || sq.File != 0 || sq.Rank != 0 {
		t.Errorf("ParseSquare(a1) = %v, %v", sq, err)
	}
	for _, bad := range []string{"", "e9", "i3", "e", "e44", "3e"} {
		if _, err := ParseSquare(bad); err == nil {
			t.Errorf("ParseSquare(%q) expected error", bad)
		}
	}
	if (Square{File: 8, Rank: 0}).InBounds() {
		t.Error("off-board square must not be in bounds")
	}
}

func TestPieceRoundTrip(t *testing.T) {
	for _, c := range []byte("PNBRQKpnbrqk") {
		p, err := ParsePiece(c)
		if err != nil {
			t.Fatalf("ParsePiece(%q): %v", c, err)
		}
		if p.String() != string(c) {
			t.Errorf("round trip %q -> %q", string(c), p.String())
		}
	}
	for _, bad := range []byte("A1z ") {
		if _, err := ParsePiece(bad); err == nil {
			t.Errorf("ParsePiece(%q) expected error", string(bad))
		}
	}
	if !(Piece{}).IsEmpty() {
		t.Error("zero Piece must be empty")
	}
}
