package main

import (
	"os"
	"strings"
)

type SpoilerEntry struct {
	Location string
	Finder   string
	Item     string
	Receiver string
}

func ParseSpoiler() map[int][]SpoilerEntry {
	file, _ := os.ReadFile("spoiler.txt")

	spoilerEntries := make(map[int][]SpoilerEntry, 0)

	currentSphere := 0
	for _, line := range strings.Split(string(file), "\n") {
		if strings.Contains(line, ": {") {
			// New Sphere
			currentSphere++
			continue
		} else if line[0] == '}' {
			// End of Sphere
			continue
		} else {
			// Location
			lastColon := strings.LastIndex(line, "): ")

			locationSide := line[:lastColon]
			itemSide := line[lastColon+3:]

			// Split locationside at last (
			lastBracket := strings.LastIndex(locationSide, "(")
			if lastBracket == -1 {
				continue
			}

			location := locationSide[:lastBracket]
			finder := locationSide[lastBracket+1:]

			lastItemBracket := strings.LastIndex(itemSide, "(")
			item := itemSide[:lastItemBracket]
			receiver := itemSide[lastItemBracket+1:]

			spoilerEntry := SpoilerEntry{
				Location: strings.Trim(location, " "),
				Finder:   finder,
				Item:     strings.Trim(item, " "),
				Receiver: strings.Trim(receiver, ")\r"),
			}
			spoilerEntries[currentSphere] = append(spoilerEntries[currentSphere], spoilerEntry)
		}
	}

	return spoilerEntries
}
