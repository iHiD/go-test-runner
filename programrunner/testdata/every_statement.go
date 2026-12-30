package main

import (
	"fmt"
	"strings"

	"solution/maze"
)

type Robot struct {
	Name string
	X, Y int
}

func (r *Robot) Step() {
	r.X++
}

type Direction int

func (d Direction) String() string {
	return [...]string{"north", "east"}[d]
}

func classify(n int) (kind string) {
	if n < 0 {
		kind = "negative"
	} else if n == 0 {
		kind = "zero"
	} else if m := n % 2; m == 0 {
		kind = "even"
	} else {
		kind = "odd"
	}
	return
}

func main() {
	var count int
	names := []string{"a", "b"}
	ages := map[string]int{"x": 1}
	robot := &Robot{Name: "r"}
	facing := Direction(1)
	for i, name := range names {
		count += i
		_ = name
	}
	for range 2 {
		robot.Step()
	}
	k := 0
	for {
		k++
		if k > 2 {
			break
		}
		continue
	}
outer:
	for j := 0; j < 3; j++ {
		switch {
		case j == 1:
			continue outer
		case j == 2:
			fallthrough
		default:
			count++
		}
	}
	var v any = 3
	switch t := v.(type) {
	case int:
		count += t
	case string:
		_ = t
	}
	ch := make(chan int, 1)
	ch <- 1
	select {
	case got := <-ch:
		count += got
	default:
	}
	add := func(by int) {
		count += by
	}
	add(5)
	{
		type count struct{}
		_ = count{}
	}
	const names2 = "c"
	defer func() { count = 0 }()
	go func() {}()
	text := "tab\there"
	fmt.Println(classify(-1), classify(0), classify(2), classify(3), strings.ToUpper(text), facing, ages)
	if x := 1; x > 0 {
		maze.Move()
	}
	func() {}()
	var err error
	_ = err
	goto end
end:
	maze.Move()
}
