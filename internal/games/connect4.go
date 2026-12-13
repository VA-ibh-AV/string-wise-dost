package games

import "encoding/json"

// Connect Four: a 7-column, 6-row board. Discs drop to the lowest free
// spot of a column; four in a row (any direction) wins. The sender is
// red (X) and moves first, when making the challenge.

const (
	C4Cols = 7
	C4Rows = 6
)

// C4Board is the Connect Four payload: 42 cells, row by row from the top.
type C4Board struct {
	Cells []string `json:"cells"`
	Moves int      `json:"moves"`
	Last  int      `json:"last"` // the cell of the latest disc
}

// ConnectFour is the game.
type ConnectFour struct{}

func (ConnectFour) Mode() Mode { return HeadToHead }

// drop puts mark in column col and returns the cell it landed in.
func (b *C4Board) drop(col int, mark string) (int, bool) {
	if col < 0 || col >= C4Cols {
		return 0, false
	}
	for row := C4Rows - 1; row >= 0; row-- {
		i := row*C4Cols + col
		if b.Cells[i] == "" {
			b.Cells[i] = mark
			b.Moves++
			b.Last = i
			return i, true
		}
	}
	return 0, false // column full
}

// line returns the four-in-a-row through cell i, if any.
func (b *C4Board) line(i int) []int {
	mark := b.Cells[i]
	r0, c0 := i/C4Cols, i%C4Cols
	for _, d := range [4][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}} {
		cells := []int{i}
		for _, sign := range []int{1, -1} {
			r, c := r0+sign*d[0], c0+sign*d[1]
			for r >= 0 && r < C4Rows && c >= 0 && c < C4Cols && b.Cells[r*C4Cols+c] == mark {
				cells = append(cells, r*C4Cols+c)
				r, c = r+sign*d[0], c+sign*d[1]
			}
		}
		if len(cells) >= 4 {
			return cells
		}
	}
	return nil
}

// Validate takes the sender's first move {"cell": column}.
func (ConnectFour) Validate(payload, _ json.RawMessage) ([]byte, []byte, error) {
	col, err := cellMove(payload)
	if err != nil {
		return nil, nil, err
	}
	b := C4Board{Cells: make([]string, C4Cols*C4Rows)}
	if _, ok := b.drop(col, "X"); !ok {
		return nil, nil, ErrBadMove
	}
	cp, _ := json.Marshal(b)
	return cp, []byte("null"), nil
}

// Move drops a disc in the column given as {"cell": column}.
func (ConnectFour) Move(payload, _, move json.RawMessage, sender bool) ([]byte, bool, []byte, error) {
	col, err := cellMove(move)
	if err != nil {
		return nil, false, nil, err
	}
	var b C4Board
	if err := json.Unmarshal(payload, &b); err != nil || len(b.Cells) != C4Cols*C4Rows {
		return nil, false, nil, ErrBadMove
	}
	mark := "O"
	if sender {
		mark = "X"
	}
	i, ok := b.drop(col, mark)
	if !ok {
		return nil, false, nil, MoveError("column_full")
	}
	next, _ := json.Marshal(b)
	if l := b.line(i); l != nil {
		res, _ := json.Marshal(TTTResult{Winner: mark, Line: l})
		return next, true, res, nil
	}
	if b.Moves == C4Cols*C4Rows {
		res, _ := json.Marshal(TTTResult{Winner: "draw"})
		return next, true, res, nil
	}
	return next, false, nil, nil
}

// Judge reads the stored result, like Tic-tac-toe.
func (ConnectFour) Judge(p, a, response json.RawMessage) (Outcome, []byte, error) {
	return TicTacToe{}.Judge(p, a, response)
}
