package moves

import (
	"sort"
	"testing"

	"chess-rules/internal/fen"
)

const startFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

func sqs(moves []fen.Square) []string {
	out := make([]string, 0, len(moves))
	for _, m := range moves {
		out = append(out, m.String())
	}
	sort.Strings(out)
	return out
}

func mustParse(t *testing.T, f string) *fen.Position {
	t.Helper()
	p, err := fen.Parse(f)
	if err != nil {
		t.Fatalf("Parse(%q): %v", f, err)
	}
	return p
}

func TestPawnDoublePush(t *testing.T) {
	p := mustParse(t, startFEN)
	legal, err := LegalMoves(p, fen.Square{File: 4, Rank: 1}) // e2
	if err != nil {
		t.Fatal(err)
	}
	if got := sqs(legal); len(got) != 2 || got[0] != "e3" || got[1] != "e4" {
		t.Errorf("e2 moves = %v, want [e3 e4]", got)
	}
	// Pawn blocked straight ahead can still step to e3.
	blocked := mustParse(t, "4k3/8/8/8/4p3/8/4P3/4K3 w - - 0 1")
	legal, err = LegalMoves(blocked, fen.Square{File: 4, Rank: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := sqs(legal); len(got) != 1 || got[0] != "e3" {
		t.Errorf("blocked pawn moves = %v, want [e3]", got)
	}
}

func TestKnightAndSliders(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/5n2/8/K3R1N1 w - - 0 1")
	// Knight g1 target squares in the clear.
	legal, err := LegalMoves(p, fen.Square{File: 6, Rank: 0})
	if err != nil {
		t.Fatal(err)
	}
	got := sqs(legal)
	if len(got) != 3 { // e2, f3(capture), h3
		t.Errorf("knight g1 moves = %v", got)
	}
	legal, err = LegalMoves(p, fen.Square{File: 4, Rank: 0}) // rook e1, blocked up the file only at f3
	if err != nil {
		t.Fatal(err)
	}
	if len(sqs(legal)) < 10 {
		t.Errorf("rook e1 expected many moves, got %v", sqs(legal))
	}
}

func TestCastlingGeneratedAndBlocked(t *testing.T) {
	p := mustParse(t, "4k3/8/8/8/8/8/8/4K2R w K - 0 1")
	legal, err := LegalMoves(p, fen.Square{File: 4, Rank: 0})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range legal {
		if m.String() == "g1" {
			found = true
		}
	}
	if !found {
		t.Errorf("Kingside castling e1-g1 missing from %v", sqs(legal))
	}

	// Enemy rook covering f1 kills castling through check.
	p2 := mustParse(t, "4k3/8/8/8/5r2/8/8/4K2R w K - 0 1")
	legal2, err := LegalMoves(p2, fen.Square{File: 4, Rank: 0})
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range legal2 {
		if m.String() == "g1" {
			t.Error("castling through attacked f1 must be illegal")
		}
	}
}

func TestInCheckAndLegalFiltersSelfCheck(t *testing.T) {
	// Fool's mate: white mated.
	p := mustParse(t, "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3")
	if !InCheck(p, fen.White) {
		t.Error("white should be in check")
	}
	legal, err := LegalMoves(p, fen.Square{File: 4, Rank: 0}) // king e1
	if err != nil {
		t.Fatal(err)
	}
	if len(legal) != 0 {
		t.Logf("king moves in mate-like position: %v", sqs(legal))
	}

	// Pinned rook may not leave the file.
	pin := mustParse(t, "4k3/4r3/8/8/8/8/8/4RK2 b - - 0 1")
	pinLegal, err := LegalMoves(pin, fen.Square{File: 4, Rank: 6}) // black rook e7 pinned
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range pinLegal {
		if m.File != 4 {
			t.Errorf("pinned rook escaped the file to %s", m)
		}
	}
}

func TestApplyMoveUpdates(t *testing.T) {
	p := mustParse(t, startFEN)
	next, err := ApplyMove(p, "e2", "e4")
	if err != nil {
		t.Fatal(err)
	}
	want := "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"
	if got := next.FEN(); got != want {
		t.Errorf("after e4:\n got  %s\n want %s", got, want)
	}

	// Castling shuffles the rook and clears rights.
	c := mustParse(t, "4k3/8/8/8/8/8/8/4K2R w K - 0 1")
	after, err := ApplyMove(c, "e1", "g1")
	if err != nil {
		t.Fatal(err)
	}
	if got := after.FEN(); got != "4k3/8/8/8/8/8/8/5RK1 b - - 1 1" {
		t.Errorf("after castling FEN = %s", got)
	}

	// Illegal moves are rejected.
	if _, err := ApplyMove(p, "e2", "e5"); err == nil {
		t.Error("e2-e5 must be rejected")
	}
	if _, err := ApplyMove(p, "e7", "e5"); err == nil {
		t.Error("moving the opponent's pawn must be rejected")
	}
	if _, err := ApplyMove(p, "z9", "e4"); err == nil {
		t.Error("bad square must be rejected")
	}
}

func TestEnPassantCapture(t *testing.T) {
	p := mustParse(t, "rnbqkbnr/ppp1pppp/8/8/3pP3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1")
	legal, err := LegalMoves(p, fen.Square{File: 3, Rank: 3}) // black pawn d4
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range legal {
		if m.String() == "e3" {
			found = true
		}
	}
	if !found {
		t.Fatalf("en passant d4xe3 missing from %v", sqs(legal))
	}
	next, err := ApplyMove(p, "d4", "e3")
	if err != nil {
		t.Fatal(err)
	}
	if !next.At(fen.Square{File: 4, Rank: 3}).IsEmpty() {
		t.Error("the white pawn on e4 must be captured en passant")
	}
	if next.At(fen.Square{File: 4, Rank: 2}).Kind != 'P' {
		t.Error("black pawn should now stand on e3")
	}
}

func TestPromotionAutoQueen(t *testing.T) {
	p := mustParse(t, "4k3/P7/8/8/8/8/8/4K3 w - - 0 1")
	next, err := ApplyMove(p, "a7", "a8")
	if err != nil {
		t.Fatal(err)
	}
	if got := next.At(fen.Square{File: 0, Rank: 7}); got.Kind != 'Q' || got.Color != fen.White {
		t.Errorf("expected auto-queen promotion, got %v", got)
	}
}

func TestLegalMovesWrongSide(t *testing.T) {
	p := mustParse(t, startFEN)
	if _, err := LegalMoves(p, fen.Square{File: 4, Rank: 6}); err == nil {
		t.Error("black piece while white to move must error")
	}
	if _, err := LegalMoves(p, fen.Square{File: 3, Rank: 3}); err == nil {
		t.Error("empty square must error")
	}
}
