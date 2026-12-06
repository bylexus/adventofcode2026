package day06

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"alexi.ch/aoc/2026/lib"
)

type Field struct {
	width int
	nodes map[int]*Node
}

type Node struct {
	id         int
	neighbours []int
	visited    bool
	coords     lib.Coord
}

type Day06 struct {
	s1    int
	s2    string
	field Field
}

func New() Day06 {
	return Day06{s1: 0, s2: "", field: Field{nodes: make(map[int]*Node)}}
}

func (d *Day06) Title() string {
	return "Day 06 - Obscured Airfield"
}

func (d *Day06) Setup() {
	// var lines = lib.ReadLines("data/06-test-data25.txt")
	// var lines = lib.ReadLines("data/06-test-data49.txt")
	// var lines = lib.ReadLines("data/06-test-data.txt")
	var lines = lib.ReadLines("data/06-data.txt")

	lineMatcher := regexp.MustCompile(`(\d+)-(.*)`)
	for _, line := range lines {
		lmatch := lineMatcher.FindStringSubmatch(line)
		if len(lmatch) > 1 {
			id := lib.StrToInt(lmatch[1])
			strNeighbours := strings.Split(lmatch[2], ",")
			neighbours := lib.Map(&strNeighbours, lib.StrToInt)
			d.createNodes(id, neighbours, true)
		}
	}
}

func (d *Day06) createNodes(nodeId int, neighbours []int, processNeighbours bool) {
	// Process new or existing node:
	node, ok := d.field.nodes[nodeId]
	if !ok {
		node = &Node{id: nodeId, neighbours: neighbours}
	} else {
		node.neighbours = slices.Concat(node.neighbours, neighbours)
		slices.Sort(node.neighbours)
		node.neighbours = slices.Compact(node.neighbours)
	}
	d.field.nodes[nodeId] = node

	// process neighbours, too, to create the other direction's connection:
	if processNeighbours {
		for _, nId := range node.neighbours {
			d.createNodes(nId, []int{nodeId}, false)
		}
	}
}

// It's a square, orthogonal grid, so we know:
// - corner nodes have only 2 connected neighbours
// - edge nodes have only 3 connected neighbours
// so we do the following:
// we walk in circles:
// - first, mark all nodes that have <= 3 neighbours. those are the outermost nodes. mark as visited
// - now, find all nodes that have at least one VISITED node. this is the 2nd ring. mark them, but only after collecting
// - repeat the last step, until the collected nodes per ring run is a single node only. that's our node.
func (d *Day06) SolveProblem1() {
	// we can skip the first ring the inner nodes do all have > 3 connections, but are not visited, so the outer ring will
	// be processed anyway if we find nodes by the condition: <= 3 neighbours OR at least a visited neighbour
	found := make([]int, 0)

	for len(found) != 1 {
		for k := range d.field.nodes {
			node := d.field.nodes[k]
			if node.visited == true {
				continue
			}
			if len(node.neighbours) <= 3 || len(d.visitedNeighbours(node)) > 0 {
				found = append(found, node.id)
			}
		}
		// fmt.Printf("Ring: %v\n", found)
		if len(found) == 1 {
			break
		}
		for _, n := range found {
			d.field.nodes[n].visited = true
		}
		found = []int{}
	}
	d.s1 = found[0]
}

func (d *Day06) resetNodes() {
	for _, n := range d.field.nodes {
		n.visited = false
	}
}

func (d *Day06) findCornerNodes() []int {
	res := []int{}
	for k, n := range d.field.nodes {
		if len(n.neighbours) == 2 {
			res = append(res, k)
		}
	}
	if len(res) != 4 {
		panic("Cannot find 4 corners")
	}
	return res
}

func (d *Day06) visitedNeighbours(node *Node) []*Node {
	res := make([]*Node, 0)
	for _, nId := range node.neighbours {
		nNode := d.field.nodes[nId]
		if nNode.visited {
			res = append(res, nNode)
		}
	}
	return res
}

func (d *Day06) unvisitedNeighbours(node *Node) []*Node {
	res := make([]*Node, 0)
	for _, nId := range node.neighbours {
		nNode := d.field.nodes[nId]
		if !nNode.visited {
			res = append(res, nNode)
		}
	}
	return res
}

// How to find coordinates of an arbitary node:
//   - if we have 2 visited neighbours:
//     the new coords is the maxX/maxY from the visited neighbours (must be the top / left neighbour)
//   - if we have 1 visited neighbour:
//     must be an edge node. the 0 coordinate of the visited neighbour is kept, the other is increased by 1.
func (d *Day06) figureOutCoordinates(node *Node) {
	if node.visited == true {
		panic("Do make sure only unvisited nodes are processed!")
	}

	visited := d.visitedNeighbours(node)
	if len(visited) == 2 {

		node.coords = lib.NewCoord2D(
			lib.Max(visited[0].coords.X, visited[1].coords.X),
			lib.Max(visited[0].coords.Y, visited[1].coords.Y),
		)
	} else if len(visited) == 1 {
		if visited[0].coords.X == 0 {
			node.coords = lib.NewCoord2D(visited[0].coords.X, visited[0].coords.Y+1)
		} else if visited[0].coords.Y == 0 {
			node.coords = lib.NewCoord2D(visited[0].coords.X+1, visited[0].coords.Y)
		} else {
			panic("Cannot happen: a node with only 1 visited neighbour must be an edge node")
		}
	} else {
		panic("Cannot happen: a node can only have 2 visited neighbours max")
	}
}

// Idea:
// start with a random corner node (only 2 neighbours).
// Assign the coordinates 0/1, 1,0 to its direct neighbours, randomly
// now walk through the collected nodes (first 2 nodes are also collected nodes):
// for each collected node, mark it as visited.
// - find unvisited neighours of all the collected nodes
// - calculate the new coordniates for the found nodes, based on the known visited neighbours
// - mark the new nodes as visited. also, those become the new "collected" set.
// - continue until no new neighbours of collected nodes can be found
//
// after that, all nodes have coordinates - find the ones you know, check them. if they do not match,
// start over, this time swapping the 2 start nodes. if it does not match either, start with another start node.
func (d *Day06) SolveProblem2() {
	// solutionNodeId := 7
	solutionNodeId := 2026
	cornerNodes := d.findCornerNodes()

	// test coords:
	// knownCoords := []lib.Coord{
	// 	lib.NewCoord2D(20, 11),
	// 	lib.NewCoord2D(22, 10),
	// 	lib.NewCoord2D(20, 12),
	// }
	// real coords:
	knownCoords := []lib.Coord{
		lib.NewCoord2D(30, 47),
		lib.NewCoord2D(59, 29),
		lib.NewCoord2D(35, 56),
	}
	startCoordPossibilities := [][]lib.Coord{
		{lib.NewCoord2D(0, 1), lib.NewCoord2D(1, 0)},
		{lib.NewCoord2D(1, 0), lib.NewCoord2D(0, 1)},
	}

outer:
	// try all 4 corner nodes as start node:
	for _, cornerNode := range cornerNodes {
		// try both possible sets of start coords for the first 2 neighbours:
		for _, startCoords := range startCoordPossibilities {
			startNode := d.field.nodes[cornerNode]
			// n1, n2 are the 2 nodes adjacent to the start node (right, bottom node)
			n1 := d.field.nodes[startNode.neighbours[0]]
			n2 := d.field.nodes[startNode.neighbours[1]]
			d.resetNodes()

			// the start node is coord 0/0 (this is offset from the solution, see below)
			startNode.coords = lib.NewCoord2D(0, 0)
			// try the given start node configuration:
			n1.coords = startCoords[0]
			n2.coords = startCoords[1]

			startNode.visited = true
			n1.visited = true
			n2.visited = true

			toProcess := []*Node{n1, n2}
			nextProcess := []*Node{}

			// process nodes until all are processed, calc their coodinates based on what we know:
			for len(toProcess) > 0 {
				// process each (visited) node in toProcess:
				// find its unvisited neighbours and process them
				for _, node := range toProcess {
					unvisitedNeighbours := d.unvisitedNeighbours(node)
					for _, unvisitedNode := range unvisitedNeighbours {

						d.figureOutCoordinates(unvisitedNode)

						unvisitedNode.visited = true
						nextProcess = append(nextProcess, unvisitedNode)
					}
				}
				toProcess = slices.Clone(nextProcess)
				nextProcess = []*Node{}
			}

			// OK, processed, now we test if we used the correct start configuration:
			// check agains known coords: calc distances between the known nodes, we use them to test our real nodes 1, 2, 3:
			d12 := knownCoords[1].Sub(knownCoords[0])
			d23 := knownCoords[2].Sub(knownCoords[1])
			d31 := knownCoords[0].Sub(knownCoords[2])

			// our known nodes #1,2,3, but with 0-based coordinates:
			testN1 := d.field.nodes[1]
			testN2 := d.field.nodes[2]
			testN3 := d.field.nodes[3]

			// we add the known distances to each known node, and check if they lead to each other:
			// n1 + d12 --> must be same point as d2's coords. (then same for n2 -> n3, n3 -> n1):
			if testN1.coords.Add(d12) == testN2.coords &&
				testN2.coords.Add(d23) == testN3.coords &&
				testN3.coords.Add(d31) == testN1.coords {
				// yes, we found a solution!
				// now we have to offset the 0-based coords to the target's coordinate system:
				solutionNode := d.field.nodes[solutionNodeId]
				offsetCoords := knownCoords[0].Sub(testN1.coords)
				solutionCoords := offsetCoords.Add(solutionNode.coords)
				// fmt.Printf("Solution node %d: %#v\n", solutionNodeId, solutionCoords)
				d.s2 = fmt.Sprintf("%d,%d", solutionCoords.Y, solutionCoords.X)
				break outer
			} else {
				// fmt.Printf("no, incorrect")
				// pass
			}
		}
	}
}

func (d *Day06) Solution1() string {
	return fmt.Sprintf("%d", d.s1)
}

func (d *Day06) Solution2() string {
	return fmt.Sprintf("%s", d.s2)
}
