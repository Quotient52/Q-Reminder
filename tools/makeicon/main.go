// Command makeicon converts Q-Reminder.png into a multi-resolution Windows
// .ico file. It is invoked by build.ps1 and has no external dependencies
// beyond the module's image packages.
package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"

	"golang.org/x/image/draw"
)

func main() {
	input := "Q-Reminder.png"
	output := "Q-Reminder.ico"
	if len(os.Args) > 1 {
		input = os.Args[1]
	}
	if len(os.Args) > 2 {
		output = os.Args[2]
	}

	srcFile, err := os.Open(input)
	if err != nil {
		fatal("open %s: %v", input, err)
	}
	src, _, err := image.Decode(srcFile)
	srcFile.Close()
	if err != nil {
		fatal("decode %s: %v", input, err)
	}

	sizes := []int{16, 32, 48, 64, 128, 256}
	type imageData struct {
		size int
		png  []byte
	}
	images := make([]imageData, 0, len(sizes))
	for _, size := range sizes {
		dst := image.NewNRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Over, nil)
		var buf bytes.Buffer
		if err := png.Encode(&buf, dst); err != nil {
			fatal("encode %dpx: %v", size, err)
		}
		images = append(images, imageData{size: size, png: buf.Bytes()})
	}

	var out bytes.Buffer
	// ICONDIR
	binary.Write(&out, binary.LittleEndian, uint16(0))
	binary.Write(&out, binary.LittleEndian, uint16(1))
	binary.Write(&out, binary.LittleEndian, uint16(len(images)))

	offset := 6 + 16*len(images)
	for _, img := range images {
		dim := byte(img.size)
		if img.size >= 256 {
			dim = 0
		}
		out.WriteByte(dim)
		out.WriteByte(dim)
		out.WriteByte(0)
		out.WriteByte(0)
		binary.Write(&out, binary.LittleEndian, uint16(1))
		binary.Write(&out, binary.LittleEndian, uint16(32))
		binary.Write(&out, binary.LittleEndian, uint32(len(img.png)))
		binary.Write(&out, binary.LittleEndian, uint32(offset))
		offset += len(img.png)
	}
	for _, img := range images {
		out.Write(img.png)
	}

	if err := os.MkdirAll(filepath.Dir(output), 0o755); err != nil && filepath.Dir(output) != "." {
		fatal("create output directory: %v", err)
	}
	if err := os.WriteFile(output, out.Bytes(), 0o644); err != nil {
		fatal("write %s: %v", output, err)
	}
	fmt.Printf("wrote %s (%d bytes, %d sizes)\n", output, out.Len(), len(images))
}

func fatal(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "makeicon: "+format+"\n", args...)
	os.Exit(1)
}
