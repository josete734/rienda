//go:build ignore

// Run go run scripts/art.go to render the original Rienda knot (build/cord.png).
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"runtime"
	"sync"
)

const tau = math.Pi * 2
const radius = .435
const resolution = 1010
const rings = 360
const samp = 2

type vec struct{ x, y, z float64 }

func (a vec) add(b vec) vec       { return vec{a.x + b.x, a.y + b.y, a.z + b.z} }
func (a vec) sub(b vec) vec       { return vec{a.x - b.x, a.y - b.y, a.z - b.z} }
func (a vec) scale(t float64) vec { return vec{a.x * t, a.y * t, a.z * t} }
func (a vec) dot(b vec) float64   { return a.x*b.x + a.y*b.y + a.z*b.z }
func (a vec) cross(b vec) vec     { return vec{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x} }
func (a vec) mag() float64        { return math.Sqrt(a.dot(a)) }
func (a vec) unit() vec           { return a.scale(1 / a.mag()) }
func sat(a float64) float64       { return max(0., min(1., a)) }
func curve(t float64) vec {
	s1, c1 := math.Sincos(t)
	s2, c2 := math.Sincos(2 * t)
	s3 := math.Sin(3 * t)
	x := s1 + 2*s2
	y := c1 - 2*c2
	z := .66 * s3
	sa, ca := math.Sincos(.36)
	return vec{(x*ca - y*sa) * 1.12, (x*sa+y*ca)*.88 + z*.13, z + .09*y}
}
func dist(t float64) float64 {
	v := (t/tau + 1) * rings
	i := int(v)
	return travel[i%rings] + (v-float64(i))*(travel[i%rings+1]-travel[i%rings])
}
func fabric(s, q float64) float64 {
	a := s + q
	b := s - q
	x, y := math.Floor(a), math.Floor(b)
	aa, bb := a-x-.5, b-y-.5
	if (int(x+y) & 1) != 0 {
		aa, bb = bb, aa
	}
	ha := .82 - 3.1*aa*aa + .25*math.Cos(bb*math.Pi) + .056*math.Cos(aa*math.Pi*8)
	hb := .82 - 3.1*bb*bb - .25*math.Cos(aa*math.Pi) + .056*math.Cos(bb*math.Pi*8)
	return max(ha, hb)
}

var centers [rings]vec
var travel [rings + 1]float64
var light = vec{-.53, -.85, .88}.unit()
var half = light.add(vec{0, 0, 1}).unit()

func shade(pos, n, tang vec, t float64) vec {
	frame := vec{tang.y, -tang.x, 0}.unit()
	side := tang.cross(frame)
	u := math.Atan2(n.dot(side), n.dot(frame)) / tau
	v := dist(t) / travel[rings]
	// A herringbone sleeve, with four filaments per stitch.
	s := v * 126
	q := u*12 + v*5
	h := fabric(s, q)
	dh := (fabric(s+.024, q) - fabric(s-.024, q)) / .048
	dq := (fabric(s, q+.024) - fabric(s, q-.024)) / .048
	normal := n.sub(tang.scale(.119 * dh)).sub(tang.cross(n).scale(.119 * dq)).unit()
	diffuse := sat(normal.dot(light)*.64 + .36)
	spec := math.Pow(sat(normal.dot(half)), 28.)
	rim := math.Pow(1-sat(n.z), 2.1) * .52
	shadow := 1.
	near := 0.
	for j := 0; j < rings; j += 4 {
		offset := centers[j].sub(pos)
		d2 := offset.dot(offset)
		if d2 > 7.5 || offset.dot(n) < -.05 {
			continue
		}
		along := offset.dot(light)
		near += sat(.25/d2) * sat(1-d2/4.0)
		if along < 0 {
			continue
		}
		c := math.Sqrt(max(0, d2-along*along))
		shadow = min(shadow, sat(.5+(c-radius)/(.24+.62*along)))
	}
	shadow = math.Sqrt(shadow)
	ao := 1. - min(.6, near*.085)
	shade := (.34 + .62*diffuse*shadow + .15*sat(-n.y*.65+.55)) * ao
	grains := .54 + .49*h
	fiber := math.Sin(6.283*(s*12+q*12) + .52*math.Sin(48*q))
	grains += .018 * fiber
	glow := (.28*spec*shadow + .10*rim) * ao
	tint := (.038*math.Cos(math.Floor(s+q)*2.1) + .04*math.Sin(math.Floor(s-q)*5.3))
	r := 1.17*math.Pow(shade, .68)*grains + tint*.4 + glow*.84
	g := (.051+.31*math.Pow(shade, 1.68)+tint*.45)*grains + glow*.91
	b := (.012+.045*shade+.024*shade*shade+.017*rim)*grains + glow*.86
	return vec{sat(r), sat(g), sat(b)}
}

func main() {
	low, high := vec{99, 99, 99}, vec{-99, -99, -99}
	for i := range rings {
		c := curve(float64(i) / rings * tau)
		centers[i] = c
		if i > 0 {
			travel[i] = travel[i-1] + c.sub(centers[i-1]).mag()
		}
		low.x = min(low.x, c.x-radius-.05)
		low.y = min(low.y, c.y-radius-.05)
		high.x = max(high.x, c.x+radius+.05)
		high.y = max(high.y, c.y+radius+.05)
	}
	travel[rings] = travel[rings-1] + centers[0].sub(centers[rings-1]).mag()
	unit := (high.x - low.x) / resolution
	height := int((high.y - low.y) / unit)
	img := image.NewNRGBA(image.Rect(0, 0, resolution, height))
	var wg sync.WaitGroup
	count := runtime.GOMAXPROCS(0)
	for w := range count {
		wg.Add(1)
		go func() {
			defer wg.Done()
			candidates := make([]int, 0, rings)
			for y := w; y < height; y += count {
				// Every subpixel in this row shares the same vertical bounds.
				// Keep the original order so overlapping strands break ties identically.
				minY := low.y + float64(y)*unit - radius
				maxY := low.y + float64(y+1)*unit + radius
				candidates = candidates[:0]
				for i, c := range centers {
					if c.y >= minY && c.y <= maxY {
						candidates = append(candidates, i)
					}
				}
				for x := range resolution {
					total := vec{}
					alpha := 0
					for a := range samp {
						for b := range samp {
							px := low.x + (float64(x)+(float64(a)+.5)/samp)*unit
							py := low.y + (float64(y)+(float64(b)+.5)/samp)*unit
							top, index := -999., -1
							for _, i := range candidates {
								c := centers[i]
								dx, dy := px-c.x, py-c.y
								d := radius*radius - dx*dx - dy*dy
								if d < 0 {
									continue
								}
								z := c.z + math.Sqrt(d)
								if z > top {
									top, index = z, i
								}
							}
							if index < 0 {
								continue
							}
							t := float64(index) / rings * tau
							var pos, n, tangent vec
							for step := range 5 {
								c := curve(t)
								dx, dy := px-c.x, py-c.y
								dz := math.Sqrt(max(.0000001, radius*radius-dx*dx-dy*dy))
								pos = vec{px, py, c.z + dz}
								const ep = .0001
								dv := curve(t + ep).sub(curve(t - ep)).scale(.5 / ep)
								delta := pos.sub(c)
								if step == 4 {
									n = delta.unit()
									tangent = dv.unit()
									break
								}
								k := delta.dot(dv) / (dv.dot(dv) + .03)
								t += min(.009, max(-.009, k))
							}
							total = total.add(shade(pos, n, tangent, t))
							alpha++
						}
					}
					if alpha > 0 {
						c := total.scale(255. / float64(alpha))
						img.SetNRGBA(x, y, color.NRGBA{uint8(c.x), uint8(c.y), uint8(c.z), uint8(255 * alpha / (samp * samp))})
					}
				}
			}
		}()
	}
	wg.Wait()
	if err := os.MkdirAll("build", 0755); err != nil {
		log.Fatal(err)
	}
	f, err := os.Create("build/cord.png")
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(resolution, height)
}
