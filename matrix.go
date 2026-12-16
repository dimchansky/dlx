package dlx

import "fmt"

// SolutionAccepter receives the solutions of an exact cover problem.
type SolutionAccepter interface {
	// AcceptSolution receives one solution and returns true to stop the search.
	//
	// exactCover holds one element per selected row, each listing the row's
	// column indices in the order they were passed to AddRow. The rows appear
	// in the order the search selected them, not in AddRow order. Both levels
	// of the slice are freshly allocated, so it is safe to retain and modify.
	//
	// AcceptSolution must not call AddRow or Solve on the matrix being solved.
	// If it panics, the matrix is left in an undefined state and must be
	// discarded.
	AcceptSolution(exactCover [][]int) bool
}

// The SolutionAccepterFunc type is an adapter to allow the use of
// ordinary functions as SolutionAccepter. If f is a function with the appropriate signature,
// SolutionAccepterFunc(f) is a SolutionAccepter that calls f.
type SolutionAccepterFunc func([][]int) bool

// AcceptSolution calls f(exactCover) and returns its result.
func (f SolutionAccepterFunc) AcceptSolution(exactCover [][]int) bool {
	return f(exactCover)
}

// Matrix represents an exact cover problem: a matrix of 0s and 1s, for which
// Solve looks for a subset of rows with exactly one 1 in every column.
//
// A Matrix is not safe for concurrent use, including concurrent calls to Solve.
type Matrix interface {
	// AddRow adds a row to the matrix. constraintsRow lists the zero-based
	// column indices of the row's 1s, in any order. The slice is not retained.
	//
	// A row with no indices is ignored: it could not cover anything. Rows have
	// no identity, so a row added twice is two rows and yields separate
	// solutions.
	//
	// AddRow panics if an index is outside [0, nColumns) or appears twice in
	// constraintsRow. The matrix is unchanged after such a panic.
	AddRow(constraintsRow ...int)

	// Solve searches for every subset of rows that has exactly one 1 in each
	// column, and passes each one to accepter. The search ends when accepter
	// returns true or when no solutions remain.
	//
	// A matrix with no columns has exactly one solution, which is empty. A
	// matrix with a column that no row covers has none.
	//
	// The order of the search is deterministic: matrices built by the same
	// sequence of AddRow calls report the same solutions in the same order.
	// It branches on the leftmost column with the fewest remaining rows, trying
	// that column's rows in AddRow order.
	//
	// Solve restores the matrix before returning, even after accepter stops the
	// search, so it can be called again and more rows can be added. Recursion
	// depth is bounded by the number of columns.
	//
	// Solve panics with a "dlx:" message if accepter is a nil interface value.
	// A nil SolutionAccepterFunc is not detected: it panics with a runtime error
	// when the first solution is reported, like any panicking accepter.
	Solve(accepter SolutionAccepter)
}

type dataObject struct {
	column                *columnObject
	up, down, left, right *dataObject

	rowStart *dataObject
}

type columnObject struct {
	dataObject
	// leftCol and rightCol link the columns that are not covered. They point
	// at column headers directly, so the search for the next column follows
	// one pointer per column instead of two. The left and right links of the
	// embedded dataObject are unused in a header.
	leftCol, rightCol *columnObject
	size              int
	index             int
}

// matrixObject is a toroidal doubly-linked list
type matrixObject struct {
	columns []columnObject
	head    *columnObject

	// lastRow holds, for every column, the serial of the last row that AddRow
	// validated against it. A row that meets its own serial there names the
	// column twice. It is kept apart from the headers, which Solve reads.
	lastRow []uint64
	// rowSerial identifies the most recent AddRow call that had a nonempty row.
	rowSerial uint64

	partialSolution []*dataObject
}

// NewMatrix creates the Matrix with the given number of columns.
// It panics with a "dlx:" message if nColumns is negative. An extremely large
// nColumns fails with a runtime allocation panic instead.
func NewMatrix(nColumns int) Matrix {
	if nColumns < 0 {
		panic(fmt.Sprintf("dlx: NewMatrix: negative column count %d", nColumns))
	}

	columns := make([]columnObject, nColumns+1)
	// initializing head
	head := &columns[0]
	headDO := &head.dataObject
	head.column = head
	head.up = headDO
	head.down = headDO
	head.leftCol = &columns[nColumns]
	head.rightCol = head
	head.index = -1
	// initializing column headers
	prevColumn := head
	for i := range columns[1:] {
		column := &columns[i+1]
		columnDO := &column.dataObject
		column.index = i
		column.column = column
		column.up = columnDO
		column.down = columnDO
		column.leftCol = prevColumn
		prevColumn.rightCol = column
		prevColumn = column
	}
	// last column points to head
	columns[nColumns].rightCol = head

	return &matrixObject{
		columns: columns,
		head:    head,
		lastRow: make([]uint64, nColumns),
	}
}

// AddRow implements Matrix.
func (m *matrixObject) AddRow(constraintsRow ...int) {
	constraintsCount := len(constraintsRow)
	if constraintsCount == 0 {
		return
	}
	m.validateRow(constraintsRow)

	rowDOs := make([]dataObject, constraintsCount)
	rowStart := &rowDOs[0]
	for i, c := range constraintsRow {
		// increment column size
		column := &m.columns[c+1]
		column.size++
		// get the neighbors, wrapping around the ends of the row
		prevUpDO := column.up
		downDO := &column.dataObject
		var leftDO, rightDO *dataObject
		if i == 0 {
			leftDO = &rowDOs[constraintsCount-1]
		} else {
			leftDO = &rowDOs[i-1]
		}
		if i+1 == constraintsCount {
			rightDO = rowStart
		} else {
			rightDO = &rowDOs[i+1]
		}
		// create data object for constraint
		do := &rowDOs[i]
		do.column = column
		do.up = prevUpDO
		do.down = downDO
		do.left = leftDO
		do.right = rightDO
		do.rowStart = rowStart
		// change links of the neighbors
		prevUpDO.down, downDO.up, leftDO.right, rightDO.left = do, do, do, do
	}
}

// validateRow panics unless row holds distinct valid column indices. It runs
// before any linking, so a rejected row leaves no trace in the matrix: the
// lastRow marks it may leave behind differ from every later serial.
func (m *matrixObject) validateRow(row []int) {
	nColumns := len(m.lastRow)
	m.rowSerial++
	serial := m.rowSerial
	lastRow := m.lastRow
	for _, c := range row {
		if c < 0 || c >= nColumns {
			panic(fmt.Sprintf("dlx: AddRow: column %d out of range [0, %d)", c, nColumns))
		}
		if lastRow[c] == serial {
			panic(fmt.Sprintf("dlx: AddRow: duplicate column %d", c))
		}
		lastRow[c] = serial
	}
}

// Solve implements Matrix.
func (m *matrixObject) Solve(accepter SolutionAccepter) {
	if accepter == nil {
		panic("dlx: Solve: nil SolutionAccepter")
	}
	m.solve(accepter)
}

// solve reports whether the accepter asked to stop. It undoes all its covering
// before returning, so a stop leaves the matrix as intact as an exhausted search.
func (m *matrixObject) solve(accepter SolutionAccepter) bool {
	head := m.head
	headRight := head.rightCol
	if headRight == head {
		return accepter.AcceptSolution(m.getExactCover())
	}

	// Branch on the leftmost column with the fewest rows. A column with no
	// rows means this branch has no solutions, so it ends the search at once.
	// No later column can have fewer than one row, so a column with one row
	// ends the scan. Neither shortcut changes which solutions are reported or
	// their order.
	c := headRight
	minSize := headRight.size
	if minSize == 0 {
		return false
	}
	if minSize > 1 {
		for jc := headRight.rightCol; jc != head; jc = jc.rightCol {
			jSize := jc.size
			if jSize >= minSize {
				continue
			}
			if jSize == 0 {
				return false
			}
			c, minSize = jc, jSize
			if minSize == 1 {
				break
			}
		}
	}

	coverColumn(c)

	stackSize := len(m.partialSolution)
	m.partialSolution = append(m.partialSolution, nil)

	stopped := false
	for r := c.down; r != &c.dataObject && !stopped; r = r.down {
		m.partialSolution[stackSize] = r

		for j := r.right; j != r; j = j.right {
			coverColumn(j.column)
		}

		stopped = m.solve(accepter)

		for j := r.left; j != r; j = j.left {
			unCoverColumn(j.column)
		}
	}
	m.partialSolution = m.partialSolution[:stackSize]
	unCoverColumn(c)

	return stopped
}

// getExactCover returns the selected rows, each listing its columns in AddRow
// order. All rows share one freshly allocated backing array; each row's
// capacity ends where the row does, so an append to one row reallocates it
// instead of overwriting the next.
func (m *matrixObject) getExactCover() [][]int {
	n := len(m.partialSolution)
	if n == 0 {
		return [][]int{}
	}
	total := 0
	for _, do := range m.partialSolution {
		rowStart := do.rowStart
		total++
		for j := rowStart.right; j != rowStart; j = j.right {
			total++
		}
	}
	ec := make([][]int, n)
	buf := make([]int, total)
	off := 0
	for i, do := range m.partialSolution {
		rowStart := do.rowStart
		start := off
		buf[off] = rowStart.column.index
		off++
		for j := rowStart.right; j != rowStart; j = j.right {
			buf[off] = j.column.index
			off++
		}
		ec[i] = buf[start:off:off]
	}
	return ec
}

func coverColumn(c *columnObject) {
	cDO := &c.dataObject
	c.rightCol.leftCol, c.leftCol.rightCol = c.leftCol, c.rightCol
	for i := c.down; i != cDO; i = i.down {
		for j := i.right; j != i; j = j.right {
			j.down.up, j.up.down = j.up, j.down
			j.column.size--
		}
	}
}

func unCoverColumn(c *columnObject) {
	cDO := &c.dataObject
	for i := c.up; i != cDO; i = i.up {
		for j := i.left; j != i; j = j.left {
			j.column.size++
			j.down.up, j.up.down = j, j
		}
	}
	c.rightCol.leftCol, c.leftCol.rightCol = c, c
}
