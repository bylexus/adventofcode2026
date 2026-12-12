package day10

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"sync"

	"alexi.ch/aoc/2026/lib"
)

type Region struct {
	area        [][]rune
	robots      []lib.Coord
	shelters    []lib.Coord
	distanceSum int
}

func (r *Region) String() string {
	s := fmt.Sprintf("Robots: %#v, Shelters: %#v\n", r.robots, r.shelters)

	for _, y := range r.area {
		for _, x := range y {
			s += fmt.Sprintf("%s", string(x))
		}
		s += "\n"
	}

	return s
}

type Day10 struct {
	s1      int
	s2      int
	regions []Region
}

func New() Day10 {
	return Day10{s1: 0, s2: 0}
}

func (d *Day10) Title() string {
	return "Day 10 - Icy Expanse"
}

func (d *Day10) Setup() {
	// var lines = lib.ReadLines("data/10-test-data.txt")
	var lines = lib.ReadLines("data/10-data.txt")

	region := Region{area: make([][]rune, 0), robots: make([]lib.Coord, 0), shelters: make([]lib.Coord, 0)}
	y := 0

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			d.regions = append(d.regions, region)
			region = Region{area: make([][]rune, 0), robots: make([]lib.Coord, 0), shelters: make([]lib.Coord, 0)}
			y = 0
			continue
		}
		region.area = append(region.area, []rune(line))
		for x := 0; x < len(line); x++ {
			if line[x] == '@' {
				region.robots = append(region.robots, lib.NewCoord2D(x, y))
			}
			if line[x] == 'S' {
				region.shelters = append(region.shelters, lib.NewCoord2D(x, y))
			}
		}
		y += 1
	}
	d.regions = append(d.regions, region)
	// for i, reg := range d.regions {
	// 	fmt.Printf("Region: %d\n", i)
	// 	fmt.Print(reg.String())
	// 	fmt.Println()
	// }
}

// A path finding problem - the last years, I implemented dijkstra - so I use it here, too.
// A* seems to be too complex for this problem.
// Additionally, we run each robot in a separate thread - this can easy be parallelized
func (d *Day10) SolveProblem1() {
	// let all the robots in all regions walk - this could be parallelized later.
	d.s1 = 1
	wg := sync.WaitGroup{}
	resChan := make(chan struct {
		regIndex int
		dist     int
	})
	for regIndex, region := range d.regions {
		for _, robot := range region.robots {
			f := func(regIndex int, reg Region, r lib.Coord) func() {
				return func() {
					shelter := d.dijkstra(reg, r)
					if shelter == nil {
						panic("Oops, something went wrong! No path to target found!")
					}
					resChan <- struct {
						regIndex int
						dist     int
					}{regIndex: regIndex, dist: shelter.dist}
					// regSum += shelter.dist
					// fmt.Printf("Reg: %d, Rob %d: Distance to shelter: %d\n", regI, robI, shelter.dist)
				}
			}(regIndex, region, robot)
			wg.Go(f)
		}
	}
	// collect result
	wg2 := sync.WaitGroup{}
	wg2.Go(func() {
		sums := make([]int, len(d.regions))
		for info := range resChan {
			sums[info.regIndex] += info.dist
		}
		d.s1 = 1
		for _, sum := range sums {
			d.s1 *= sum
		}
	})
	wg.Wait()
	close(resChan)
	wg2.Wait()
}

func (d *Day10) SolveProblem2() {
	d.s2 = 0
}

func (d *Day10) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day10) Solution2() string {
	return fmt.Sprintf("%d", d.s2)
}

type Node struct {
	coord lib.Coord
	node  rune
	dist  int
}

var dirs []lib.Coord = []lib.Coord{
	lib.NewCoord2D(0, -1), // Up
	lib.NewCoord2D(1, 0),  // Right
	lib.NewCoord2D(0, 1),  // Down
	lib.NewCoord2D(-1, 0), // Left
}

func (d *Day10) dijkstra(region Region, robot lib.Coord) *Node {
	// Setup
	unvisited := map[lib.Coord]*Node{}
	visited := map[lib.Coord]*Node{}
	robotNode := &Node{coord: robot, node: region.area[robot.Y][robot.X], dist: 0}
	queue := []*Node{robotNode}

	for y := 0; y < len(region.area); y++ {
		for x := 0; x < len(region.area[y]); x++ {
			if region.area[y][x] != '#' {
				coord := lib.NewCoord2D(x, y)
				unvisited[coord] = &Node{coord: coord, node: region.area[coord.Y][coord.X], dist: math.MaxInt}
			}
		}
	}
	delete(unvisited, robot)
	visited[robot] = robotNode

	// run
	for len(queue) > 0 {
		// act node is the front in the queue: each run must sort the queue so that the min dist entries are at the front
		// mark the act node as visited.
		actNode := queue[0]
		queue = slices.Clone(queue[1:])
		delete(unvisited, actNode.coord)
		visited[actNode.coord] = actNode

		// We reached the shelter - we're done!
		if actNode.node == 'S' {
			return actNode
		}

		// get unvisited neighbours and update their distance to the start:
		for _, dir := range dirs {
			neighbour := unvisited[actNode.coord.Add(dir)]
			if neighbour != nil {
				if neighbour.dist > actNode.dist+1 {
					neighbour.dist = actNode.dist + 1
				}
				queue = append(queue, neighbour)
			}
		}

		// sort queue: min dist at the start
		slices.SortFunc(queue, func(nodeA, nodeB *Node) int {
			return nodeA.dist - nodeB.dist
		})
	}

	return nil
}
