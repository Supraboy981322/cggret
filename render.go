package main

import (
	"os"
	"fmt"
	"time"
	"golang.org/x/term"
)

func (r *Renderer) Refresh() {
	for y, l := range r.Frame {
		for x, c := range l {
			if r.Prev[y][x] == r.Frame[y][x] {
				r.Insert(y, x, c)
			}
		}
	}
}

func (r *Renderer) Redraw() {
	r.Cls()
	for i, l := range r.Frame {
		fmt.Printf(string(l))
		if len(r.Prev) <= i {
			r.Prev = append(r.Prev, l)
		} else { r.Prev[i] = l }
	}
}

func (r *Renderer) Run(quit chan bool) {
	r.Init()
	r.Redraw()
	for {
		select {
		 case <-quit:
			r.DeInit()
			return
		 default:
			r.Refresh()
			time.Sleep(100 * time.Millisecond)
			continue
		}
	}
}

func (r *Renderer) DeInit() {
	fmt.Print("\033[?25h")
}

func (r *Renderer) Init() {
	var err error
	fmt.Print("\033[?25l")
	r.Out.Fd = int(os.Stdout.Fd())
	if !term.IsTerminal(r.Out.Fd) {
		fmt.Fprintf(os.Stderr, "not a terminal, sorry. (can't get size)")
		r.DeInit()
		os.Exit(1)
	}

	r.Cols, r.Rows, err = term.GetSize(r.Out.Fd)
	if err != nil {
		fmt.Fprintf(os.Stderr, "err getting term size:  %v", err)
		r.DeInit()
		os.Exit(1)
	}
	for l := range r.Rows+1 {
		r.Frame = append(r.Frame, []byte{})
		for _ = range r.Cols+1 {
			r.Frame[l] = append(r.Frame[l], byte(' '))
		}
	}
}

func (r *Renderer) Insert(row int, col int, thing byte) {
	if row > r.Rows {
		r.erout("attempt to insert in row beyond term height", nil)
	};if col > r.Cols {
		r.erout("attempt to insert in col beyond term width", nil)
	}

	if len(r.Frame) <= row {
		for _ = range row-len(r.Frame) {
			r.Frame = append(r.Frame, []byte{})
		}
	};if len(r.Frame[row]) <= col {
		for l := range col-len(r.Frame[row]) {
			r.Frame[l] = append(r.Frame[l], ' ')
		}
	}; r.Frame[row][col] = thing

	if len(r.Prev) <= row {
		for _ = range row-len(r.Prev) {
			r.Prev= append(r.Prev, []byte{})
		}
	};if len(r.Prev[row]) <= col {
		for l := range col-len(r.Prev[row]) {
			r.Prev[l] = append(r.Prev[l], ' ')
		}
	}; r.Prev[row][col] = thing
	
	fmt.Printf("\033[%d;%dH%s", row, col, string(thing))
}
