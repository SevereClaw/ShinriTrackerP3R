package patch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"io"
	"strings"

	"github.com/andybalholm/brotli"
)

const (
	sectionName   = ".p3r\x00\x00\x00\x00"
	headerSize    = 32
	sectionHeader = 40
)

var little = binary.LittleEndian

type section struct {
	name                                   string
	virtualSize, address, fileSize, offset uint32
}

type asset struct{ entry, body, size uint64 }

// App gives access to the web files that Tauri embeds in a 64-bit Windows program.
type App struct {
	data           []byte
	pe, opt, table int
	base           uint64
	sections       []section
	assets         map[string]asset
}

// Open reads a program. It does not look for the web files yet.
func Open(data []byte) (app *App, err error) {
	// A half-written or damaged file can point anywhere.
	defer func() {
		if recover() != nil {
			app, err = nil, errors.New("the program is damaged")
		}
	}()
	if string(data[:2]) != "MZ" {
		return nil, errors.New("not a Windows program")
	}
	a := &App{data: data}
	a.pe = int(little.Uint32(data[60:]))
	a.opt = a.pe + 24
	if little.Uint16(data[a.opt:]) != 0x20b {
		return nil, errors.New("not a 64-bit program")
	}
	a.table = a.opt + int(little.Uint16(data[a.pe+20:]))
	a.base = little.Uint64(data[a.opt+24:])
	for i := range int(little.Uint16(data[a.pe+6:])) {
		header := data[a.table+sectionHeader*i:]
		s := section{string(header[:8]), little.Uint32(header[8:]), little.Uint32(header[12:]), little.Uint32(header[16:]), little.Uint32(header[20:])}
		if uint64(s.offset)+uint64(s.fileSize) > uint64(len(data)) {
			return nil, errors.New("the program is incomplete")
		}
		a.sections = append(a.sections, s)
	}
	return a, nil
}

// Theme returns the version of the theme in the program, or "" for the original.
func (a *App) Theme() string {
	for _, s := range a.sections {
		if s.name == sectionName {
			version, _, _ := strings.Cut(string(a.data[s.offset:s.offset+headerSize]), "\x00")
			if version == "" {
				return "unknown"
			}
			return version
		}
	}
	return ""
}

func (a *App) findAssets() error {
	if a.assets != nil {
		return nil
	}
	a.assets = map[string]asset{}
	for _, s := range a.sections {
		if !strings.HasPrefix(s.name, ".rdata") {
			continue
		}
		start, end := uint64(s.offset), uint64(s.offset)+uint64(s.fileSize)
		delta := a.base + uint64(s.address) - start
		inside := func(at, size uint64) bool { return at >= start && at < end && size <= end-at }
		// Each entry is the pointer to the path, its length, the pointer to the data and its length.
		for at := start; at+32 <= end; at += 8 {
			path, pathSize := little.Uint64(a.data[at:])-delta, little.Uint64(a.data[at+8:])
			body, size := little.Uint64(a.data[at+16:])-delta, little.Uint64(a.data[at+24:])
			if pathSize < 2 || pathSize >= 200 || size == 0 || !inside(path, pathSize) || !inside(body, size) {
				continue
			}
			name := a.data[path : path+pathSize]
			if name[0] == '/' && bytes.IndexByte(name, '.') > 0 {
				a.assets[string(name)] = asset{at, body, size}
			}
		}
	}
	if len(a.assets) == 0 {
		return errors.New("the program has no web files")
	}
	return nil
}

func (a *App) text(path string) (string, error) {
	file := a.assets[path]
	text, err := io.ReadAll(brotli.NewReader(bytes.NewReader(a.data[file.body : file.body+file.size])))
	return string(text), err
}

func align(value, step uint32) uint32 { return (value + step - 1) / step * step }

// replace returns the program with the files in a new section. Windows already relocates their pointers.
func (a *App) replace(files map[string]string, version string) ([]byte, error) {
	header := a.table + sectionHeader*len(a.sections)
	if header+sectionHeader > int(little.Uint32(a.data[a.opt+60:])) {
		return nil, errors.New("the program has no room for another section")
	}
	memoryStep, fileStep := little.Uint32(a.data[a.opt+32:]), little.Uint32(a.data[a.opt+36:])
	var address uint32
	for _, s := range a.sections {
		address = max(address, align(s.address+max(s.virtualSize, s.fileSize), memoryStep))
	}
	start := align(uint32(len(a.data)), fileStep)
	data := make([]byte, start)
	copy(data, a.data)

	blob := make([]byte, headerSize)
	copy(blob[:headerSize-1], version)
	place := func(content []byte) uint32 {
		at := address + uint32(len(blob))
		blob = append(blob, content...)
		blob = append(blob, make([]byte, align(uint32(len(blob)), 16)-uint32(len(blob)))...)
		return at
	}
	for path, text := range files {
		var packed bytes.Buffer
		writer := brotli.NewWriterLevel(&packed, brotli.BestCompression)
		io.WriteString(writer, text)
		if err := writer.Close(); err != nil {
			return nil, err
		}
		entry := a.assets[path].entry
		little.PutUint64(data[entry+16:], a.base+uint64(place(packed.Bytes())))
		little.PutUint64(data[entry+24:], uint64(packed.Len()))
	}
	a.replaceIcons(data, place)
	used := uint32(len(blob))
	size := align(used, fileStep)
	data = append(append(data, blob...), make([]byte, size-used)...)

	copy(data[header:], sectionName)
	for i, value := range []uint32{used, address, size, start, 0, 0, 0, 0x40000040} {
		little.PutUint32(data[header+8+4*i:], value)
	}
	little.PutUint16(data[a.pe+6:], uint16(len(a.sections)+1))
	little.PutUint32(data[a.opt+8:], little.Uint32(data[a.opt+8:])+size)
	little.PutUint32(data[a.opt+56:], align(address+used, memoryStep))
	little.PutUint32(data[a.opt+64:], 0)
	return data, nil
}
