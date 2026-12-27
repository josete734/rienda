package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
)

// A fixed QR Model 2, version 10-L, byte mode. Pairing URLs stay on this
// machine: neither an image service nor a remote QR encoder sees the ticket.
func qrData(value string) string {
	if len(value) > 271 {
		return ""
	}
	b := make([]byte, 0, 274)
	b = append(b, 0x40|byte(len(value)>>12), byte(len(value)>>4), byte(len(value)<<4))
	for i := range len(value) {
		b[len(b)-1] |= value[i] >> 4
		b = append(b, value[i]<<4)
	}
	for pad := byte(0xec); len(b) < 274; pad ^= 0xfd {
		b = append(b, pad)
	}
	blocks := [][]byte{b[:68], b[68:136], b[136:205], b[205:]}
	var payload []byte
	for i := 0; i < 69; i++ {
		for _, part := range blocks {
			if i < len(part) {
				payload = append(payload, part[i])
			}
		}
	}
	for i, part := range blocks {
		blocks[i] = qrParity(part)
	}
	for i := 0; i < 18; i++ {
		for _, part := range blocks {
			payload = append(payload, part[i])
		}
	}
	const n = 57
	var used, dark [n][n]bool
	set := func(x, y int, ink bool) {
		if x >= 0 && x < n && y >= 0 && y < n {
			used[y][x] = true
			dark[y][x] = ink
		}
	}
	for i := 0; i < n; i++ {
		set(i, 6, i%2 == 0)
		set(6, i, i%2 == 0)
	}
	target := func(x, y, r int) {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				d := max(dx, -dx, dy, -dy)
				set(x+dx, y+dy, d == r-1 || d <= r-3)
			}
		}
	}
	target(3, 3, 4)
	target(n-4, 3, 4)
	target(3, n-4, 4)
	for _, x := range []int{6, 28, 50} {
		for _, y := range []int{6, 28, 50} {
			if (x == 6 && y != 28) || (x == 50 && y == 6) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(x+dx, y+dy, max(dx, -dx, dy, -dy) != 1)
				}
			}
		}
	}
	for i := range 18 {
		v := 0xa4d3&(1<<i) != 0
		set(n-11+i%3, i/3, v)
		set(i/3, n-11+i%3, v)
	}
	// Level L, mask 0. Write both copies of the format information.
	for i := range 15 {
		v := 0x77c4&(1<<i) != 0
		switch {
		case i < 6:
			set(8, i, v)
		case i < 8:
			set(8, i+1, v)
		case i == 8:
			set(7, 8, v)
		default:
			set(14-i, 8, v)
		}
		if i < 8 {
			set(n-1-i, 8, v)
		} else {
			set(8, n-15+i, v)
		}
	}
	set(8, n-8, true)
	bit := 0
	up := true
	for right := n - 1; right > 0; right -= 2 {
		if right == 6 {
			right--
		}
		for i := range n {
			y := i
			if up {
				y = n - 1 - i
			}
			for x := right; x >= right-1; x-- {
				if used[y][x] {
					continue
				}
				if bit >= len(payload)*8 {
					return ""
				}
				ink := payload[bit/8]&(128>>(bit%8)) != 0
				dark[y][x] = ink != ((x+y)%2 == 0)
				bit++
			}
		}
		up = !up
	}
	if bit != len(payload)*8 {
		return ""
	}
	const scale = 6
	img := image.NewGray(image.Rect(0, 0, (n+8)*scale, (n+8)*scale))
	for y := range img.Bounds().Dy() {
		for x := range img.Bounds().Dx() {
			i, j := x/scale-4, y/scale-4
			if i < 0 || j < 0 || i >= n || j >= n || !dark[j][i] {
				img.SetGray(x, y, color.Gray{Y: 255})
			}
		}
	}
	var result bytes.Buffer
	if png.Encode(&result, img) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(result.Bytes())
}

// Reed–Solomon error-correction bytes required by the QR format.
func qrParity(data []byte) []byte {
	mul := func(a, b byte) byte {
		var p byte
		for b != 0 {
			if b&1 != 0 {
				p ^= a
			}
			high := a&128 != 0
			a <<= 1
			if high {
				a ^= 0x1d
			}
			b >>= 1
		}
		return p
	}
	generator := make([]byte, 19)
	generator[0] = 1
	root := byte(1)
	for degree := 1; degree <= 18; degree++ {
		for i := degree; i > 0; i-- {
			generator[i] ^= mul(generator[i-1], root)
		}
		root = mul(root, 2)
	}
	work := make([]byte, len(data)+18)
	copy(work, data)
	for i := range data {
		factor := work[i]
		for j, c := range generator {
			work[i+j] ^= mul(factor, c)
		}
	}
	return work[len(data):]
}
