// Package moves implements chess move generation, check detection and
// applying moves.
package moves

import (
	"fmt"

	"chess-rules/internal/fen"
)

var knightOffsets = [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
var kingOffsets = [8][2]int{{0, 1}, {1, 1}, {1, 0}, {1, -1}, {0, -1}, {-1, -1}, {-1, 0}, {-1, 1}}
var rookRays = [4][2]int{{0, 1}, {0, -1}, {1, 0}, {-1, 0}}
var bishopRays = [4][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}

// Attacked reports whether square sq is attacked by any piece of color by.
func Attacked(p *fen.Position, by fen.Color, sq fen.Square) bool {
	// Pawns: a white pawn on (f±1, r-1) attacks (f, r).
	pawnRank := sq.Rank - 1
	if by == fen.Black {
		pawnRank = sq.Rank + 1
	}
	for _, df := range []int{-1, 1} {
		s := fen.Square{File: sq.File + df, Rank: pawnRank}
		if pc := p.At(s); !pc.IsEmpty() && pc.Color == by && pc.Kind == 'P' {
			return true
		}
	}
	// Knights and king.
	for _, off := range knightOffsets {
		s := fen.Square{File: sq.File + off[0], Rank: sq.Rank + off[1]}
		if pc := p.At(s); !pc.IsEmpty() && pc.Color == by && pc.Kind == 'N' {
			return true
		}
	}
	for _, off := range kingOffsets {
		s := fen.Square{File: sq.File + off[0], Rank: sq.Rank + off[1]}
		if pc := p.At(s); !pc.IsEmpty() && pc.Color == by && pc.Kind == 'K' {
			return true
		}
	}
	// Sliders: rook/queen on rook rays, bishop/queen on bishop rays.
	for _, ray := range rookRays {
		f, r := sq.File+ray[0], sq.Rank+ray[1]
		for f >= 0 && f <= 7 && r >= 0 && r <= 7 {
			pc := p.Board[r][f]
			if !pc.IsEmpty() {
				if pc.Color == by && (pc.Kind == 'R' || pc.Kind == 'Q') {
					return true
				}
				break
			}
			f += ray[0]
			r += ray[1]
		}
	}
	for _, ray := range bishopRays {
		f, r := sq.File+ray[0], sq.Rank+ray[1]
		for f >= 0 && f <= 7 && r >= 0 && r <= 7 {
			pc := p.Board[r][f]
			if !pc.IsEmpty() {
				if pc.Color == by && (pc.Kind == 'B' || pc.Kind == 'Q') {
					return true
				}
				break
			}
			f += ray[0]
			r += ray[1]
		}
	}
	return false
}

// FindKing returns the square of the king of color c.
func FindKing(p *fen.Position, c fen.Color) (fen.Square, error) {
	for r := 0; r < 8; r++ {
		for f := 0; f < 8; f++ {
			if pc := p.Board[r][f]; pc.Kind == 'K' && pc.Color == c {
				return fen.Square{File: f, Rank: r}, nil
			}
		}
	}
	return fen.Square{}, fmt.Errorf("no %s king on the board", c)
}

// InCheck reports whether the king of color c is attacked.
func InCheck(p *fen.Position, c fen.Color) bool {
	ks, err := FindKing(p, c)
	if err != nil {
		return false
	}
	return Attacked(p, c.Other(), ks)
}

// PseudoMoves returns pseudo-legal moves from a square (no self-check
// filtering). Castling is only generated when rights, occupancy and attacked
// conditions all hold.
func PseudoMoves(p *fen.Position, from fen.Square) []fen.Square {
	piece := p.At(from)
	if piece.IsEmpty() || !from.InBounds() {
		return nil
	}
	var out []fen.Square
	addIf := func(s fen.Square) {
		if s.InBounds() {
			out = append(out, s)
		}
	}
	try := func(s fen.Square, capturesOnly bool) bool {
		if !s.InBounds() {
			return false
		}
		target := p.At(s)
		if target.IsEmpty() {
			if !capturesOnly {
				addIf(s)
			}
			return true // keep walking rays
		}
		if target.Color != piece.Color {
			addIf(s)
		}
		return false
	}

	switch piece.Kind {
	case 'P':
		dir := 1
		startRank := 1
		if piece.Color == fen.Black {
			dir = -1
			startRank = 6
		}
		one := fen.Square{File: from.File, Rank: from.Rank + dir}
		if one.InBounds() && p.At(one).IsEmpty() {
			addIf(one)
			two := fen.Square{File: from.File, Rank: from.Rank + 2*dir}
			if from.Rank == startRank && p.At(two).IsEmpty() {
				addIf(two)
			}
		}
		ep := p.EPTarget()
		for _, df := range []int{-1, 1} {
			d := fen.Square{File: from.File + df, Rank: from.Rank + dir}
			if !d.InBounds() {
				continue
			}
			target := p.At(d)
			if (!target.IsEmpty() && target.Color != piece.Color) || d == ep {
				addIf(d)
			}
		}
	case 'N':
		for _, off := range knightOffsets {
			try(fen.Square{File: from.File + off[0], Rank: from.Rank + off[1]}, false)
		}
	case 'K':
		for _, off := range kingOffsets {
			try(fen.Square{File: from.File + off[0], Rank: from.Rank + off[1]}, false)
		}
		out = append(out, castlingMoves(p, from, piece)...)
	case 'B':
		for _, ray := range bishopRays {
			f, r := from.File+ray[0], from.Rank+ray[1]
			for try(fen.Square{File: f, Rank: r}, false) {
				f += ray[0]
				r += ray[1]
			}
		}
	case 'R':
		for _, ray := range rookRays {
			f, r := from.File+ray[0], from.Rank+ray[1]
			for try(fen.Square{File: f, Rank: r}, false) {
				f += ray[0]
				r += ray[1]
			}
		}
	case 'Q':
		for _, ray := range append(rookRays[:], bishopRays[:]...) {
			f, r := from.File+ray[0], from.Rank+ray[1]
			for try(fen.Square{File: f, Rank: r}, false) {
				f += ray[0]
				r += ray[1]
			}
		}
	}
	return out
}

func castlingMoves(p *fen.Position, from fen.Square, king fen.Piece) []fen.Square {
	var out []fen.Square
	homeRank := 0
	if king.Color == fen.Black {
		homeRank = 7
	}
	if from != (fen.Square{File: 4, Rank: homeRank}) {
		return nil
	}
	if InCheck(p, king.Color) {
		return nil
	}
	clearK := fen.Square{File: 5, Rank: homeRank}
	clearQ1 := fen.Square{File: 1, Rank: homeRank}
	clearQ2 := fen.Square{File: 2, Rank: homeRank}
	clearQ3 := fen.Square{File: 3, Rank: homeRank}

	if king.Color == fen.White {
		if p.HasRight('K') &&
			p.At(clearK).IsEmpty() && p.At(fen.Square{File: 6, Rank: 0}).IsEmpty() &&
			p.Board[0][7] == (fen.Piece{Kind: 'R', Color: fen.White}) &&
			!Attacked(p, fen.Black, clearK) && !Attacked(p, fen.Black, fen.Square{File: 6, Rank: 0}) {
			out = append(out, fen.Square{File: 6, Rank: 0})
		}
		if p.HasRight('Q') &&
			p.At(clearQ1).IsEmpty() && p.At(clearQ2).IsEmpty() && p.At(clearQ3).IsEmpty() &&
			p.Board[0][0] == (fen.Piece{Kind: 'R', Color: fen.White}) &&
			!Attacked(p, fen.Black, clearQ3) && !Attacked(p, fen.Black, clearQ2) {
			out = append(out, fen.Square{File: 2, Rank: 0})
		}
		return out
	}
	if p.HasRight('k') &&
		p.At(fen.Square{File: 5, Rank: 7}).IsEmpty() && p.At(fen.Square{File: 6, Rank: 7}).IsEmpty() &&
		p.Board[7][7] == (fen.Piece{Kind: 'R', Color: fen.Black}) &&
		!Attacked(p, fen.White, fen.Square{File: 5, Rank: 7}) && !Attacked(p, fen.White, fen.Square{File: 6, Rank: 7}) {
		out = append(out, fen.Square{File: 6, Rank: 7})
	}
	if p.HasRight('q') &&
		p.At(fen.Square{File: 1, Rank: 7}).IsEmpty() && p.At(fen.Square{File: 2, Rank: 7}).IsEmpty() && p.At(fen.Square{File: 3, Rank: 7}).IsEmpty() &&
		p.Board[7][0] == (fen.Piece{Kind: 'R', Color: fen.Black}) &&
		!Attacked(p, fen.White, fen.Square{File: 3, Rank: 7}) && !Attacked(p, fen.White, fen.Square{File: 2, Rank: 7}) {
		out = append(out, fen.Square{File: 2, Rank: 7})
	}
	return out
}

// LegalMoves returns the legal moves from a square: pseudo-legal moves that
// do not leave the mover's own king in check.
func LegalMoves(p *fen.Position, from fen.Square) ([]fen.Square, error) {
	piece := p.At(from)
	if piece.IsEmpty() {
		return nil, fmt.Errorf("no piece on %s", from)
	}
	if piece.Color != p.ToMove {
		return nil, nil
	}
	var out []fen.Square
	for _, to := range PseudoMoves(p, from) {
		next := applyPseudo(p, from, to)
		if !InCheck(next, piece.Color) {
			out = append(out, to)
		}
	}
	return out, nil
}

// applyPseudo performs the board mechanics of a move (captures, en passant,
// castling rook shuffle, auto-queen promotion, clock and right updates)
// without validating it.
func applyPseudo(p *fen.Position, from, to fen.Square) *fen.Position {
	next := *p
	next.Board = p.Board
	piece := p.At(from)
	target := p.At(to)
	isCapture := !target.IsEmpty()

	// En passant capture: pawn moves diagonally onto the empty EP square.
	if piece.Kind == 'P' && to == p.EPTarget() && target.IsEmpty() {
		isCapture = true
		captured := fen.Square{File: to.File, Rank: from.Rank}
		next.Set(captured, fen.Piece{})
	}

	next.Set(from, fen.Piece{})
	moved := piece
	if piece.Kind == 'P' && (to.Rank == 7 || to.Rank == 0) {
		moved = fen.Piece{Kind: 'Q', Color: piece.Color}
	}
	next.Set(to, moved)

	// Castling: king moved two files; move the rook too.
	if piece.Kind == 'K' && to.File-from.File == 2 {
		rookFrom := fen.Square{File: 7, Rank: from.Rank}
		rookTo := fen.Square{File: 5, Rank: from.Rank}
		next.Set(rookFrom, fen.Piece{})
		next.Set(rookTo, fen.Piece{Kind: 'R', Color: piece.Color})
	}
	if piece.Kind == 'K' && from.File-to.File == 2 {
		rookFrom := fen.Square{File: 0, Rank: from.Rank}
		rookTo := fen.Square{File: 3, Rank: from.Rank}
		next.Set(rookFrom, fen.Piece{})
		next.Set(rookTo, fen.Piece{Kind: 'R', Color: piece.Color})
	}

	// Castling rights.
	if piece.Kind == 'K' {
		if piece.Color == fen.White {
			next.DropRight('K')
			next.DropRight('Q')
		} else {
			next.DropRight('k')
			next.DropRight('q')
		}
	}
	corners := map[fen.Square]byte{
		{File: 0, Rank: 0}: 'Q', {File: 7, Rank: 0}: 'K',
		{File: 0, Rank: 7}: 'q', {File: 7, Rank: 7}: 'k',
	}
	if r, ok := corners[from]; ok {
		next.DropRight(r)
	}
	if r, ok := corners[to]; ok {
		next.DropRight(r)
	}

	// En passant target.
	next.EP = ""
	if piece.Kind == 'P' && to.Rank-from.Rank == 2*parseDir(piece.Color) {
		next.EP = fen.Square{File: from.File, Rank: from.Rank + parseDir(piece.Color)}.String()
	}

	// Clocks and side to move.
	if piece.Kind == 'P' || isCapture {
		next.Halfmove = 0
	} else {
		next.Halfmove++
	}
	if p.ToMove == fen.Black {
		next.Fullmove++
	}
	next.ToMove = p.ToMove.Other()
	return &next
}

func parseDir(c fen.Color) int {
	if c == fen.White {
		return 1
	}
	return -1
}

// ApplyMove validates and plays a move given in coordinate notation,
// returning the resulting position.
func ApplyMove(p *fen.Position, fromStr, toStr string) (*fen.Position, error) {
	from, err := fen.ParseSquare(fromStr)
	if err != nil {
		return nil, err
	}
	to, err := fen.ParseSquare(toStr)
	if err != nil {
		return nil, err
	}
	legal, err := LegalMoves(p, from)
	if err != nil {
		return nil, err
	}
	ok := false
	for _, s := range legal {
		if s == to {
			ok = true
			break
		}
	}
	if !ok {
		return nil, fmt.Errorf("illegal move %s%s", fromStr, toStr)
	}
	return applyPseudo(p, from, to), nil
}
