package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"github.com/jroimartin/gocui"
)

var welcomeDone = false
var tuiConn net.Conn
var nameSubmitted = false

func layout(g *gocui.Gui) error {
	maxX, maxY := g.Size()

	// Chat view
	if v, err := g.SetView("chat", 0, 0, maxX-1, maxY-4); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Chat"
		v.Wrap = true
	}

	// Input view
	if v, err := g.SetView("input", 0, maxY-3, maxX-1, maxY-1); err != nil {
		if err != gocui.ErrUnknownView {
			return err
		}
		v.Title = "Input"
		v.Editable = true
	}

	_, err := g.SetCurrentView("input")

	return err

}

func startTUI() error {
	welcomeDone = false
	nameSubmitted = false

	g, err := gocui.NewGui(gocui.OutputNormal)
	if err != nil {
		return err
	}
	defer g.Close()

	conn, err := connectToServer("localhost:8989")
	if err != nil {
		return err
	}
	defer conn.Close()
	tuiConn = conn

	go readMessages(g, conn)

	g.SetManagerFunc(layout)
	if err := g.SetKeybinding("input", gocui.KeyEnter, gocui.ModNone, sendMessage); err != nil {
		return err
	}
	if err := g.SetKeybinding("", gocui.KeyCtrlC, gocui.ModNone, quit); err != nil {
		return err
	}

	return g.MainLoop()
}
func quit(g *gocui.Gui, v *gocui.View) error {
	return gocui.ErrQuit
}
func connectToServer(address string) (net.Conn, error) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, err
	}

	return conn, nil
}
func readMessages(g *gocui.Gui, conn net.Conn) {
	scanner := bufio.NewScanner(conn)
	var welcome strings.Builder

	for scanner.Scan() {
		message := scanner.Text()

		if !welcomeDone {
			welcome.WriteString(message + "\n")

			if strings.Contains(message, "[ENTER YOUR NAME]:") {
				g.Update(func(g *gocui.Gui) error {
					v, err := g.View("chat")
					if err != nil {
						return err
					}

					fmt.Fprint(v, welcome.String())
					return nil
				})

				welcomeDone = true
			}
			continue
		}

		g.Update(func(g *gocui.Gui) error {
			v, err := g.View("chat")
			if err != nil {
				return err
			}

			fmt.Fprintln(v, message)
			return nil
		})
	}
}
func sendMessage(g *gocui.Gui, v *gocui.View) error {
	message := strings.TrimSpace(v.Buffer())

	if message == "" {
		v.Clear()
		return nil
	}

	if !nameSubmitted {
		chatView, err := g.View("chat")
		if err != nil {
			return err
		}
		chatView.Clear()
	}

	_, err := tuiConn.Write([]byte(message + "\n"))
	if err != nil {
		return err
	}

	if !nameSubmitted {
		nameSubmitted = true
	}

	v.Clear()
	v.SetCursor(0, 0)

	return nil
}
