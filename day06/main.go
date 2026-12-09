package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type coord struct {
	x, y int
}

func (c coord) String() string { return fmt.Sprintf("%d,%d", c.x, c.y) }

func main() {
	fmt.Println("part 1:", part1(input))
	targets := map[string]coord{
		"1": {47, 30},
		"2": {29, 59},
		"3": {56, 35},
	}
	fmt.Println("part 2:", part2(input, targets, "2026"))
}

type graph map[string]map[string]bool
type grid [][]string

func (g graph) link(from, to string) {
	if g[from] == nil {
		g[from] = make(map[string]bool)
	}
	g[from][to] = true
}

func (g graph) connect(a, b string) {
	g.link(a, b)
	g.link(b, a)
}

func (g graph) unconnect(from, to string) {
	delete(g[from], to)
	delete(g[to], from)
}

func parseInput(input string) graph {
	lines := strings.Fields(input)

	g := graph{}

	for _, line := range lines {
		light, res, _ := strings.Cut(line, "-")
		connections := strings.Split(res, ",")

		for _, connection := range connections {
			g.connect(light, connection)
		}
	}
	return g
}

func (g graph) leastConnections(lights []string) string {
	return slices.MinFunc(lights, func(a, b string) int {
		return cmp.Compare(len(g[a]), len(g[b]))
	})
}

func (g graph) aCorner() string {
	lights := slices.Collect(maps.Keys(g))
	return g.leastConnections(lights)
}

func (g graph) untangle() grid {
	sideLen := int(math.Sqrt(float64(len(g))))

	gr := make(grid, sideLen)
	for i := range gr {
		gr[i] = make([]string, sideLen)
	}

	current := g.aCorner()
	for x := range sideLen {
		gr[0][x] = current

		next := g.leastConnections(slices.Collect(maps.Keys(g[current])))
		if x+1 < sideLen {
			g.unconnect(current, next)
		}
		current = next
	}

	for y := 1; y < sideLen; y++ {
		for x := range sideLen {
			prev := gr[y-1][x]
			next := slices.Collect(maps.Keys(g[prev]))[0]
			gr[y][x] = next
			g.unconnect(prev, next)
			if x-1 >= 0 {
				g.unconnect(gr[y][x-1], gr[y][x])
			}
		}
	}
	return gr
}

func part1(input string) int {
	wires := parseInput(input)
	layout := wires.untangle()
	res, _ := strconv.Atoi(layout[len(layout)/2][len(layout)/2])
	return res
}

func (a coord) add(b coord) coord { return coord{a.x + b.x, a.y + b.y} }
func (a coord) sub(b coord) coord { return coord{a.x - b.x, a.y - b.y} }
func (a coord) mul(k int) coord   { return coord{a.x * k, a.y * k} }
func (a coord) div(k int) coord   { return coord{a.x / k, a.y / k} }

func (gr grid) positions() map[string]coord {
	positions := map[string]coord{}
	for y, row := range gr {
		for x, light := range row {
			positions[light] = coord{x, y}
		}
	}
	return positions
}

// Idea (rotate/flip the grid to match lights 1-3) was mine;
// got help with the math to solve it generally (Cramer's rule).
func part2(input string, targets map[string]coord, need string) coord {
	wires := parseInput(input)
	layout := wires.untangle()
	positions := layout.positions()

	c12 := positions["2"].sub(positions["1"])
	c13 := positions["3"].sub(positions["1"])
	c1n := positions[need].sub(positions["1"])
	t12 := targets["2"].sub(targets["1"])
	t13 := targets["3"].sub(targets["1"])

	a, b := c12.x, c12.y
	c, d := c13.x, c13.y
	det := a*d - b*c

	right := t12.mul(d).sub(t13.mul(b)).div(det)
	down := t13.mul(a).sub(t12.mul(c)).div(det)

	return targets["1"].add(right.mul(c1n.x)).add(down.mul(c1n.y))
}
