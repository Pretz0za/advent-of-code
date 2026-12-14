package day3

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/pretz0za/advent-of-code/2026/pkg/parse"
)

var validCharacter = byte('#')

type gridMap struct {
	strMap string
	rows   int
	cols   int
}

type squareDelta struct {
	rowDelta int
	colDelta int
}

type point struct {
	x uint8
	y uint8
}
type square struct {
	points [4]point
}

type dbgState struct {
	seenSquares map[square]struct{}
}

var dbg = dbgState{}

func init() {
	dbg.seenSquares = make(map[square]struct{})
}

func (sq *square) sortSquarePoints() {
	slices.SortFunc(sq.points[:], func(a, b point) int {
		if a.x != b.x {
			return cmp.Compare(a.x, b.x)
		}
		return cmp.Compare(a.y, b.y)
	})
}

func NewMap(strMap string) gridMap {
	newLines := strings.Count(strMap, "\n")
	println(fmt.Sprintf("parsed map with %d rows and %d cols\n", newLines, len(strMap)/(newLines+1)+1))
	return gridMap{strMap, newLines, len(strMap)/(newLines+1) + 1}
}

func (m *gridMap) At(row, col int) byte {
	return m.strMap[(row*m.cols)+col]
}

func (m *gridMap) InBoundsAndEqualTo(row, col int, value byte) bool {
	return (row < m.rows && col < m.cols && row >= 0 && col >= 0 && m.At(row, col) == value)
}

func canMakeSquareAt(grid *gridMap, row, col, sideLength int) bool {
	if !grid.InBoundsAndEqualTo(row, col, validCharacter) {
		return false
	}
	if !grid.InBoundsAndEqualTo(row+sideLength, col, validCharacter) {
		return false
	}
	if !grid.InBoundsAndEqualTo(row, col+sideLength, validCharacter) {
		return false
	}
	if !grid.InBoundsAndEqualTo(row+sideLength, col+sideLength, validCharacter) {
		return false
	}

	return true
}

func canMakeRotatedSquareAt(grid *gridMap, row, col int, delta squareDelta) bool {
	if !grid.InBoundsAndEqualTo(row, col, validCharacter) {
		return false
	}

	sq := square{}

	sq.points[0] = point{uint8(row), uint8(col)}
	row += delta.rowDelta
	col += delta.colDelta

	if !grid.InBoundsAndEqualTo(row, col, validCharacter) {
		return false
	}

	sq.points[1] = point{uint8(row), uint8(col)}
	row += delta.colDelta
	col -= delta.rowDelta

	if !grid.InBoundsAndEqualTo(row, col, validCharacter) {
		return false
	}

	sq.points[2] = point{uint8(row), uint8(col)}
	row -= delta.rowDelta
	col -= delta.colDelta

	if !grid.InBoundsAndEqualTo(row, col, validCharacter) {
		return false
	}

	sq.points[3] = point{uint8(row), uint8(col)}
	sq.sortSquarePoints()

	if _, exists := dbg.seenSquares[sq]; exists {
		println("double counted")
		for i := range 4 {
			println(fmt.Sprintf("(%d, %d)", sq.points[i].x, sq.points[i].y))
		}
	}

	dbg.seenSquares[sq] = struct{}{}

	return true
}

func countSquaresAt(grid *gridMap, row, col int) int {
	if grid.At(row, col) != validCharacter {
		return 0
	}

	count := 0

	for i := col + 1; i < grid.cols; i++ {
		if grid.At(row, i) != validCharacter {
			continue
		}
		if canMakeSquareAt(grid, row, col, i-col) {
			count++
		}
	}

	return count
}

func countSquaresWithRotationAt(grid *gridMap, row, col int) int {
	println(fmt.Sprintf("counting squares at %d, %d", row, col))
	if grid.At(row, col) != validCharacter {
		println("early return, not a # on initial corner")
		return 0
	}

	count := 0

	for i := row + 1; i < grid.rows; i++ {
		for j := col + 1; j < grid.cols; j++ {
			println(fmt.Sprintf("checking against %d, %d", i, j))
			if grid.At(i, j) != validCharacter {
				println("not a #")
				continue
			}
			println("found a # on bottom right section, checking delta")
			delta := squareDelta{i - row, j - col}
			if canMakeRotatedSquareAt(grid, row, col, delta) {
				println("found one")
				count++
			}
		}
	}

	println(count)
	return count
}

func SolveDay3Part1(filepath string) int {
	str := parse.ParseStringFile(filepath)
	grid := NewMap(str)
	count := 0

	for i := range grid.rows {
		for j := range grid.cols {
			count += countSquaresAt(&grid, i, j)
		}
	}
	return count
}

func SolveDay3Part2(filepath string) int {
	str := parse.ParseStringFile(filepath)
	grid := NewMap(str)
	count := 0

	for i := range grid.rows {
		for j := range grid.cols {
			count += countSquaresWithRotationAt(&grid, i, j)
		}
	}
	return count + SolveDay3Part1(filepath)
}
