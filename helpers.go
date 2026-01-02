package main

import ("fmt";"os")

type (
	WrCenter struct {}
	WrC interface {
		H(y, str string)
		V(x, str string)
		B(str string)
	}
)

func (r *Renderer) Cls() {
	fmt.Print("\033[H\033[2J")
}

func (r *Renderer) Reset() {
	r.Cls()
	if r.Frame == nil { return }
	for l, _ := range r.Frame {
		if r.Frame[l] == nil { return }
		for c, _ := range r.Frame[l] {
			r.Insert(l, c, ' ')
		}
	}
}

func (r *Renderer) erout(str string, err error) {
	r.DeInit()
	r.Cls()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%s\n\t%v", str, err)
		os.Exit(1)
	} else {
		fmt.Fprintf(os.Stderr, "%s\n", str)
	}
}

func (r *Renderer) Write(y, x int, str string) {
	for i, c := range str {
		r.Insert(y, x+i, byte(c))
	}
}

func (w WrCenter) H(y int, str string) {
	l := len(str)-1
	r.Write(y, (r.Cols/2)-(l/2), str)
}

func (w WrCenter) V(x int, str string) {
	r.Write((r.Rows/2), x, str)
}

func (w WrCenter) B(str string) {
	l := len(str)-1
	r.Write((r.Rows/2), (r.Cols/2)-(l/2), str)
}
