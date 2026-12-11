package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type coord struct {
	x, y int
}

func (c coord) String() string    { return fmt.Sprintf("%d,%d", c.x, c.y) }
func (a coord) add(b coord) coord { return coord{a.x + b.x, a.y + b.y} }
func (a coord) sub(b coord) coord { return coord{a.x - b.x, a.y - b.y} }
func (a coord) div(k int) coord   { return coord{a.x / k, a.y / k} }

func parseCoord(input string) (c coord) {
	fmt.Sscanf(input, "%d,%d", &c.x, &c.y)
	return
}

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

type locations map[string]coord

func (locs locations) has(name string) bool {
	_, ok := locs[name]
	return ok
}

func resolveLocations(instructions []string) locations {
	locs := locations{}

	for {
		changed := false
		for _, instruction := range instructions {
			fields := strings.Fields(instruction)
			loc := fields[0]

			if locs.has(loc) {
				continue
			}
			if fields[2] == "at" {
				locs[loc] = parseCoord(fields[3])
				changed = true
				continue
			}
			if fields[3] == "from" && locs.has(fields[4]) {
				locs[loc] = locs[fields[4]].add(parseCoord(fields[2]))
				changed = true
				continue
			}
			if fields[2] == "between" && locs.has(fields[3]) && locs.has(fields[5]) {
				diff := locs[fields[3]].sub(locs[fields[5]])
				locs[loc] = locs[fields[5]].add(diff.div(2))
				changed = true
				continue
			}
		}
		if !changed {
			break
		}
	}
	return locs
}

func part1(input string) coord {
	instructions := strings.Split(input, "\n")
	locs := resolveLocations(instructions)

	if !locs.has("SHOVEL") {
		panic("puzzle cannot be solved")
	}

	return locs["SHOVEL"]
}

func part2(input string) coord {
	instructions := strings.Split(input, "\n")
	locs := resolveLocations(instructions)

	fmt.Printf("locs: %v\n", locs)

	if !locs.has("X") {
		fmt.Println("this puzzle cannot be solved")
	}

	return locs["X"]
}
