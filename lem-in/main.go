package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Helper Functions
func findRoom(rooms []Room, name string) *Room {
	for i := range rooms {
		if rooms[i].Name == name {
			return &rooms[i]
		}
	}
	return nil
}
func findPaths(rooms []Room, start string, end string) [][]string {
	paths := [][]string{}
	blocked := make(map[string]bool)

	for {
		path := findPath(rooms, start, end, blocked)

		if len(path) == 0 {
			break
		}

		paths = append(paths, path)

		// Block the middle rooms
		for i := 1; i < len(path)-1; i++ {
			blocked[path[i]] = true
		}
	}

	return paths
}

func findPath(rooms []Room, start string, end string, blocked map[string]bool) []string {
	queue := [][]string{{start}}
	visited := make(map[string]bool)

	visited[start] = true

	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]

		current := path[len(path)-1]

		if current == end {
			return path
		}

		room := findRoom(rooms, current)

		for _, next := range room.Links {
			if visited[next] || blocked[next] {
				continue
			}

			visited[next] = true

			newPath := append([]string{}, path...)
			newPath = append(newPath, next)

			queue = append(queue, newPath)
		}
	}

	return []string{}
}

func moveAnt(ant *Ant, occupied map[string]bool, start string, end string) string {
	if ant.Pos >= len(ant.Path)-1 {
		return ""
	}

	nextPos := ant.Pos + 1
	nextRoom := ant.Path[nextPos]

	if nextRoom != end && occupied[nextRoom] {
		return ""
	}

	currentRoom := ant.Path[ant.Pos]

	if currentRoom != start {
		delete(occupied, currentRoom)
	}

	ant.Pos = nextPos

	if nextRoom != end {
		occupied[nextRoom] = true
	}

	return ant.Name + "-" + nextRoom
}

func choosePath(paths [][]string, counts []int) int {
	best := 0

	for i := 1; i < len(paths); i++ {
		current := len(paths[i]) + counts[i]
		bestValue := len(paths[best]) + counts[best]

		if current < bestValue {
			best = i
		}
	}

	return best
}

func parseRoom(line string) (Room, error) {
	parts := strings.Fields(line)

	if len(parts) != 3 {
		return Room{}, errors.New("invalid room definition")
	}

	x, err := strconv.Atoi(parts[1])
	if err != nil {
		return Room{}, errors.New("invalid room coordinate")
	}

	y, err := strconv.Atoi(parts[2])
	if err != nil {
		return Room{}, errors.New("invalid room coordinate")
	}

	return Room{
		Name: parts[0],
		X:    x,
		Y:    y,
	}, nil
}

//Hepler functions Ends

type Room struct {
	Name  string
	X     int
	Y     int
	Links []string
}

type Ant struct {
	Name string
	Path []string
	Pos  int
}

func main() {
	file, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error: cannot open file")
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	// Number of ants
	scanner.Scan()

	antCount, err := strconv.Atoi(scanner.Text())
	if err != nil {
		fmt.Println("Invalid number of ants")
		return
	}

	var rooms []Room
	var tunnels [][2]string

	start := ""
	end := ""

	for scanner.Scan() {
		line := scanner.Text()

		if err := scanner.Err(); err != nil {
			fmt.Println("Error reading file:", err)
			return
		}

		// Start room
		if line == "##start" {
			if !scanner.Scan() {
				fmt.Println("Error: missing start room")
				return
			}

			room, err := parseRoom(scanner.Text())
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			rooms = append(rooms, room)
			start = room.Name

			continue
		}
		// End room
		if line == "##end" {
			if !scanner.Scan() {
				fmt.Println("Error: missing end room")
				return
			}

			room, err := parseRoom(scanner.Text())
			if err != nil {
				fmt.Println("Error:", err)
				return
			}

			rooms = append(rooms, room)
			end = room.Name

			continue
		}

		// Tunnel
		if strings.Contains(line, "-") {
			parts := strings.Split(line, "-")

			if len(parts) == 2 {
				tunnels = append(tunnels, [2]string{
					parts[0],
					parts[1],
				})
			}

			continue
		}

		// Room
		parts := strings.Fields(line)

		if len(parts) == 3 {
			x, _ := strconv.Atoi(parts[1])
			y, _ := strconv.Atoi(parts[2])

			room := Room{
				Name: parts[0],
				X:    x,
				Y:    y,
			}

			rooms = append(rooms, room)
		}
	}

	// Connect tunnels
	for _, tunnel := range tunnels {
		room1 := findRoom(rooms, tunnel[0])
		room2 := findRoom(rooms, tunnel[1])

		if room1 != nil && room2 != nil {
			room1.Links = append(room1.Links, room2.Name)
			room2.Links = append(room2.Links, room1.Name)
		}
	}

	// Find first path
	paths := findPaths(rooms, start, end)

	// Create ants
	ants := []Ant{}

	pathCounts := make([]int, len(paths))

	for i := 1; i <= antCount; i++ {
		pathIndex := choosePath(paths, pathCounts)

		pathCounts[pathIndex]++

		ant := Ant{
			Name: fmt.Sprintf("L%d", i),
			Path: paths[pathIndex],
			Pos:  0,
		}

		ants = append(ants, ant)
	}
	// Move ants
	occupied := make(map[string]bool)

	for {
		moves := []string{}
		finished := 0

		for i := range ants {
			if ants[i].Pos == len(ants[i].Path)-1 {
				finished++
				continue
			}

			result := moveAnt(&ants[i], occupied, start, end)

			if result != "" {
				moves = append(moves, result)
			}

			if ants[i].Pos == len(ants[i].Path)-1 {
				finished++
			}
		}

		if len(moves) > 0 {
			fmt.Println(strings.Join(moves, " "))
		}

		if finished == len(ants) {
			break
		}
	}
}
