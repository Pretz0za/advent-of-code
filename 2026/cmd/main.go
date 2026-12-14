package main

import (
	"fmt"
	"os"

	"github.com/pretz0za/advent-of-code/2026/day1"
	"github.com/pretz0za/advent-of-code/2026/day2"
	"github.com/pretz0za/advent-of-code/2026/day3"
	"github.com/pretz0za/advent-of-code/2026/pkg/parse"
)

func main() {
	if len(os.Args) == 1 {
		panic("provide the day as the first command line argument")
	}

	day := os.Args[1]

	switch day {

	case "1":
		mostCommon := day1.MostCommonK(parse.ParseIntsFile(os.Args[2]), 3)
		println(fmt.Sprintf("%d, %d, %d, %d", mostCommon[0], mostCommon[1], mostCommon[2], mostCommon[0]*mostCommon[1]*mostCommon[2]))

	case "1.5":
		leastCommon := day1.LeastCommonK(parse.ParseIntsFile(os.Args[2]), 3)
		println(fmt.Sprintf("%d, %d, %d, %d", leastCommon[0], leastCommon[1], leastCommon[2], leastCommon[0]*leastCommon[1]*leastCommon[2]))

	case "2":
		distance := day2.DistanceTravelled(parse.ParseStringFile(os.Args[2]))
		println(distance)

	case "2.5":
		optimal := day2.DistanceTravelled(day2.OptimalOrdering(parse.ParseStringFile(os.Args[2])))
		println(optimal)

	case "3":
		count := day3.SolveDay3Part1(os.Args[2])
		println(count)

	case "3.5":
		count := day3.SolveDay3Part2(os.Args[2])
		println(count)
	default:

	}
}
