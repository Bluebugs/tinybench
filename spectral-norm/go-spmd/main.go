package main

import (
	"flag"
	"fmt"
	"lanes"
	"math"
	"reduce"
	"strconv"
)

var n = 0

type Vec []float64

func evala(i int, j int) int {
	return (i+j)*(i+j+1)/2 + i + 1
}

// evalaVarying mirrors evala(i, j) with j varying across SIMD lanes.
// i is uniform; the result is a per-lane int.
func evalaVarying(i int, j lanes.Varying[int]) lanes.Varying[int] {
	s := i + j
	return s*(s+1)/2 + i + 1
}

// evalaTransVarying mirrors evala(j, i) with j varying across SIMD lanes.
// i is uniform; the result is a per-lane int.
func evalaTransVarying(j lanes.Varying[int], i int) lanes.Varying[int] {
	s := j + i
	return s*(s+1)/2 + j + 1
}

func times(v, u Vec) {
	for i := 0; i < len(v); i++ {
		var acc lanes.Varying[float64]
		go for j, uj := range u {
			acc += uj / float64(evalaVarying(i, j))
		}
		v[i] = reduce.Add(acc)
	}
}

func times_trans(v, u Vec) {
	for i := 0; i < len(v); i++ {
		var acc lanes.Varying[float64]
		go for j, uj := range u {
			acc += uj / float64(evalaTransVarying(j, i))
		}
		v[i] = reduce.Add(acc)
	}
}

func a_times_transp(v, u Vec) {
	x := make(Vec, len(u))
	times(x, u)
	times_trans(v, x)
}

func main() {
	flag.Parse()
	if flag.NArg() > 0 {
		n, _ = strconv.Atoi(flag.Arg(0))
	}

	u := make(Vec, n)
	v := make(Vec, n)
	for i := range u {
		u[i] = 1
		v[i] = 1
	}
	for i := 0; i < 10; i++ {
		a_times_transp(v, u)
		a_times_transp(u, v)
	}
	var vBv, vv float64
	for i, vi := range v {
		vBv += u[i] * vi
		vv += vi * vi
	}
	fmt.Printf("%0.9f\n", math.Sqrt(vBv/vv))
}
