package main

import (
	"os"
	"strings"
)

type SphereEntry struct {
	Finder   string
	Receiver string
	Item     string
	Location string
	Game     string
}

func ParseSpheres() []SphereEntry {

	file, _ := os.ReadFile("spheres.txt")

	sphereEntries := make([]SphereEntry, 0)

	for _, line := range strings.Split(string(file), "\n") {
		split := strings.Split(line, "\t")

		sphereEntry := SphereEntry{
			Finder:   strings.Trim(split[1], " "),
			Receiver: strings.Trim(split[2], " "),
			Item:     strings.Trim(split[3], " "),
			Location: strings.Trim(split[4], " "),
			Game:     strings.Trim(split[5], " \r"),
		}

		sphereEntries = append(sphereEntries, sphereEntry)
	}

	return sphereEntries
}
