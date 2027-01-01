package patch

import (
	"embed"
	"fmt"
)

//go:embed theme/icon
var icons embed.FS

const (
	iconType  = 3
	groupType = 14
)

func icon(size int) []byte {
	data, _ := icons.ReadFile(fmt.Sprintf("theme/icon/%d.png", size))
	return data
}

// resources returns the offsets of the data entries of one resource type by their number.
func (a *App) resources(kind uint32) map[uint32]int {
	found := map[uint32]int{}
	for _, s := range a.sections {
		if s.name != ".rsrc\x00\x00\x00" {
			continue
		}
		tree := a.data[s.offset : s.offset+s.fileSize]
		// The levels are type, number and language. The highest bit marks another level.
		children := func(at uint32) [][2]uint32 {
			count := uint32(little.Uint16(tree[at+12:])) + uint32(little.Uint16(tree[at+14:]))
			list := [][2]uint32{}
			for i := range count {
				entry := tree[at+16+8*i:]
				list = append(list, [2]uint32{little.Uint32(entry), little.Uint32(entry[4:]) &^ (1 << 31)})
			}
			return list
		}
		for _, types := range children(0) {
			if types[0] != kind {
				continue
			}
			for _, number := range children(types[1]) {
				for _, language := range children(number[1]) {
					found[number[0]] = int(s.offset + language[1])
				}
			}
		}
	}
	return found
}

func (a *App) offset(address uint32) int {
	for _, s := range a.sections {
		if address >= s.address && address < s.address+s.fileSize {
			return int(address - s.address + s.offset)
		}
	}
	return -1
}

// replaceIcons points the icons of the program to new pictures. place stores a picture and returns its address.
func (a *App) replaceIcons(data []byte, place func([]byte) uint32) {
	pictures := a.resources(iconType)
	for _, group := range a.resources(groupType) {
		list := a.offset(little.Uint32(data[group:]))
		if list < 0 {
			continue
		}
		for i := range int(little.Uint16(data[list+4:])) {
			item := data[list+6+14*i:]
			size := int(item[0])
			if size == 0 {
				size = 256
			}
			picture, entry := icon(size), pictures[uint32(little.Uint16(item[12:]))]
			if picture == nil || entry == 0 {
				continue
			}
			little.PutUint32(item[8:], uint32(len(picture)))
			little.PutUint32(data[entry:], place(picture))
			little.PutUint32(data[entry+4:], uint32(len(picture)))
		}
	}
}
