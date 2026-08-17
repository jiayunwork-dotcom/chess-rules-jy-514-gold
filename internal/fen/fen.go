// Package fen parses and serializes Forsyth-Edwards Notation positions.
package fen

import (
	"fmt"
	"strconv"
	"strings"
)

// Color is a side.
type Color int

// The two sides.
const (
	White Color = iota
	Black
)

// String returns "w" or "b".
func (c Color) String() string {
	if c == White {
		return "w"
	}
	return "b"
}

// Other returns the opponent's color.
func (c Color) Other() Color {
	if c == White {
		return Black
	}
	return White
}

// Piece is a colored chess man. The zero value is the empty square.
type Piece struct {
	Kind  byte // 'P','N','B','R','Q','K'; 0 = empty
	Color Color
}

// IsEmpty reports whether the piece is the empty-square value.
func (p Piece) IsEmpty() bool { return p.Kind == 0 }

func (p Piece) String() string {
	if p.IsEmpty() {
		return "."
	}
	if p.Color == White {
		return string(p.Kind)
	}
	return strings.ToLower(string(p.Kind))
}

// ParsePiece converts a FEN letter ('P'..'k') into a Piece.
func ParsePiece(b byte) (Piece, error) {
	up := b
	col := White
	if b >= 'a' && b <= 'z' {
		up = b - 'a' + 'A'
		col = Black
	}
	switch up {
	case 'P', 'N', 'B', 'R', 'Q', 'K':
		return Piece{Kind: up, Color: col}, nil
	}
	return Piece{}, fmt.Errorf("invalid piece letter %q", string(b))
}

// Square is a board coordinate: File 0..7 = a..h, Rank 0..7 = 1..8.
type Square struct {
	File, Rank int
}

// InBounds reports whether the square lies on the board.
func (s Square) InBounds() bool {
	return s.File >= 0 && s.File <= 7 && s.Rank >= 0 && s.Rank <= 7
}

func (s Square) String() string {
	if !s.InBounds() {
		return "??"
	}
	return string(rune('a'+s.File)) + strconv.Itoa(s.Rank+1)
}

// ParseSquare converts "e4" style coordinates into a Square.
func ParseSquare(s string) (Square, error) {
	if len(s) != 2 {
		return Square{}, fmt.Errorf("invalid square %q", s)
	}
	f := int(s[0] - 'a')
	r := int(s[1] - '1')
	if f < 0 || f > 7 || r < 0 || r > 7 {
		return Square{}, fmt.Errorf("invalid square %q", s)
	}
	return Square{File: f, Rank: r}, nil
}

// Position is a full chess position.
type Position struct {
	Board    [8][8]Piece // [rank][file]
	ToMove   Color
	Castling string // subset of "KQkq" in canonical order
	EP       string // en passant target square or "-"
	Halfmove int
	Fullmove int
}

// At returns the piece on a square.
func (p *Position) At(s Square) Piece {
	if !s.InBounds() {
		return Piece{}
	}
	return p.Board[s.Rank][s.File]
}

// Set places a piece on a square.
func (p *Position) Set(s Square, pc Piece) {
	p.Board[s.Rank][s.File] = pc
}

// HasRight reports whether a castling right ('K','Q','k','q') is present.
func (p *Position) HasRight(r byte) bool {
	return strings.IndexByte(p.Castling, r) >= 0
}

// DropRight removes a castling right if present.
func (p *Position) DropRight(r byte) {
	p.Castling = strings.ReplaceAll(p.Castling, string(r), "")
}

// EPTarget returns the en passant target square; off-board when unset.
func (p *Position) EPTarget() Square {
	if p.EP == "" || p.EP == "-" {
		return Square{File: -1, Rank: -1}
	}
	sq, _ := ParseSquare(p.EP)
	return sq
}

// Parse validates and parses a six-field FEN string.
func Parse(fen string) (*Position, error) {
	fields := strings.Fields(fen)
	if len(fields) != 6 {
		return nil, fmt.Errorf("want 6 FEN fields, got %d", len(fields))
	}
	pos := &Position{}

	ranks := strings.Split(fields[0], "/")
	if len(ranks) != 8 {
		return nil, fmt.Errorf("board field must have 8 ranks, got %d", len(ranks))
	}
	for i, rankStr := range ranks {
		rank := 7 - i
		file := 0
		for j := 0; j < len(rankStr); j++ {
			ch := rankStr[j]
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
				continue
			}
			pc, err := ParsePiece(ch)
			if err != nil {
				return nil, fmt.Errorf("rank %d: %w", rank+1, err)
			}
			if file > 7 {
				return nil, fmt.Errorf("rank %d overflows 8 squares", rank+1)
			}
			pos.Board[rank][file] = pc
			file++
		}
		if file != 8 {
			return nil, fmt.Errorf("rank %d sums to %d squares, want 8", rank+1, file)
		}
	}

	switch fields[1] {
	case "w":
		pos.ToMove = White
	case "b":
		pos.ToMove = Black
	default:
		return nil, fmt.Errorf("bad side to move %q", fields[1])
	}

	if fields[2] != "-" {
		seen := map[byte]bool{}
		for i := 0; i < len(fields[2]); i++ {
			c := fields[2][i]
			switch c {
			case 'K', 'Q', 'k', 'q':
				if seen[c] {
					return nil, fmt.Errorf("duplicate castling right %q", string(c))
				}
				seen[c] = true
			default:
				return nil, fmt.Errorf("bad castling char %q", string(c))
			}
		}
		pos.Castling = fields[2]
	}

	if fields[3] != "-" {
		ep, err := ParseSquare(fields[3])
		if err != nil {
			return nil, fmt.Errorf("bad en passant square: %w", err)
		}
		wantRank := 2 // "3": pawn that just moved was white's
		if pos.ToMove == White {
			wantRank = 5 // "6": black pawn just moved
		}
		if ep.Rank != wantRank {
			return nil, fmt.Errorf("en passant square %q inconsistent with side to move %s", fields[3], pos.ToMove)
		}
		pos.EP = fields[3]
	}

	hm, err := strconv.Atoi(fields[4])
	if err != nil || hm < 0 {
		return nil, fmt.Errorf("bad halfmove clock %q", fields[4])
	}
	pos.Halfmove = hm
	fm, err := strconv.Atoi(fields[5])
	if err != nil || fm < 1 {
		return nil, fmt.Errorf("bad fullmove number %q", fields[5])
	}
	pos.Fullmove = fm

	return pos, nil
}

// FEN serializes the position back to a six-field string.
func (p *Position) FEN() string {
	var b strings.Builder
	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			pc := p.Board[rank][file]
			if pc.IsEmpty() {
				empty++
				continue
			}
			if empty > 0 {
				b.WriteString(strconv.Itoa(empty))
				empty = 0
			}
			b.WriteString(pc.String())
		}
		if empty > 0 {
			b.WriteString(strconv.Itoa(empty))
		}
		if rank > 0 {
			b.WriteByte('/')
		}
	}
	castling := p.Castling
	if castling == "" {
		castling = "-"
	}
	ep := p.EP
	if ep == "" {
		ep = "-"
	}
	return fmt.Sprintf("%s %s %s %s %d %d", b.String(), p.ToMove, castling, ep, p.Halfmove, p.Fullmove)
}
