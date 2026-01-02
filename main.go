package main

import (
	"os"
	"fmt"
	"time"
	"syscall"
	"os/signal"
)

type (
	Game struct {
		P1 Player
		P2 Player
	}
	Player struct {
		Pos int
		S []byte
		Points int
	}
	OUT struct {
		Fd int
	}
	Renderer struct {
		Cols int
		Rows int
		Frame [][]byte
		Prev [][]byte
		Out OUT 
		WrC WrCenter
	}
)

var (
	r Renderer
	g Game
	quit = make(chan bool)
	sigs = make(chan os.Signal, 1)
)

func init() {
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	quit := make(chan bool)
	go r.Run(quit)
	time.Sleep(10*time.Millisecond)
	
	for _ = range (r.Rows / 10) {
		g.P1.S = append(g.P1.S, '#')
		g.P2.S = append(g.P2.S, '#')
	}
	g.P1.Pos = (r.Rows/2)-(len(g.P1.S)/2)
	g.P2.Pos = (r.Rows/2)-(len(g.P2.S)/2)
}

func main() {
	go func() {
		_ = <-sigs
		quit <- true
	}()

	r.WrC.H((r.Rows/2)-1, "pong")
	r.WrC.H((r.Rows/2)+1, "(just a clone)")

	time.Sleep(1000 * time.Millisecond)
	fmt.Printf("\033[%d;0H", r.Rows)

	r.Reset()
	for l := range r.Rows {
		r.Insert(l, r.Cols/2, '|')
	}

	foo := len(g.P1.S)/2
	for _, b := range g.P1.S {
		r.Insert((g.P1.Pos+foo), 3, b)
		r.Insert((g.P2.Pos+foo), r.Cols-2, b)
		foo--

	}

	<-quit
	r.Cls()
	r.DeInit()
}
