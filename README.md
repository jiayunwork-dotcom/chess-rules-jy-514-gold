# chess-rules

FEN parsing/validation and legal move generation for standard chess,
standard library only. No engine search, no UI — just the rules layer.

## Build & Test

```sh
go build ./...
go test ./...
```

## Usage

```sh
chess-rules moves <fen> e2          # legal moves from a square
chess-rules apply <fen> e2 e4       # play a move, print the new FEN
chess-rules check <fen>             # is the side to move in check?
chess-rules fen <fen>               # validate and normalize a FEN
```

Notes: pawn moves reaching the last rank auto-promote to a queen. Castling is
generated when the rights, empty squares and attacked-square conditions hold.

## Packages

- `internal/fen` — FEN parse/serialize, squares, pieces
- `internal/moves` — pseudo-legal/legal move generation, check detection,
  applying moves with full state updates

## Example

```sh
chess-rules moves "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1" e2
```
