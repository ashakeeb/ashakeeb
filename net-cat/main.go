package main

import (
	"bufio"

	"fmt"
	"net"
	"os"
	"strings"
	"sync"
	"time"
)

var clients = make(map[net.Conn]string)
var clientRooms = make(map[net.Conn]string)
var clientsMu sync.Mutex

const maxClients = 10

var history []string
var logFile *os.File

func main() {
	//saving chat logs to a file.
	var err error
	logFile, err = os.OpenFile("chat.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error opening chat log:", err)
		return
	}
	defer logFile.Close()

	port := "8989"
	verbose := false
	tui := false

	args := os.Args[1:]

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "-p":
			if i+1 >= len(args) {
				fmt.Println("[USAGE]: go run . [-p port] or go run . <port>")
				return
			}
			i++
			port = args[i]

		case "-v":
			verbose = true

		case "-tui":
			tui = true

		default:
			if strings.HasPrefix(args[i], "-") {
				fmt.Println("[USAGE]: go run . [-p port] [-v] [-tui]")
				return
			}
			port = args[i]
		}
	}

	if tui {
		if err := startTUI(); err != nil {
			fmt.Println("TUI error:", err)
		}
		return
	}

	if verbose {
		fmt.Println("Verbose mode enabled")
	}

	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	if port == "0" {
		fmt.Println("Error: port must be between 1 and 65535")
		return
	}

	defer listener.Close()

	fmt.Println("Listening on port", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error:", err)
			continue
		}

		if verbose {
			fmt.Println("Client connected:", conn.RemoteAddr())
		}

		go handleClient(conn) // simultaneously connections
	}

}
func handleClient(conn net.Conn) {
	clientsMu.Lock()

	if len(clients) >= maxClients {
		clientsMu.Unlock()
		conn.Write([]byte("Server is full. Try again later.\n"))
		conn.Close()
		return
	}

	clientsMu.Unlock()

	conn.Write([]byte(`Welcome to TCP-Chat!
         _nnnn_
        dGGGGMMb
       @p~qp~~qMb
       M|@||@) M|
       @,----.JM|
      JS^\__/  qKL
     dZP        qKRb
    dZP          qKKb
   fZP            SMMb
   HZM            MMMM
   FqM            MMMM
 __| ".        |\dS"qML
  |    '.       | ' \Zq
_)      \.___.,|     .'
\____   )MMMMMP|   .'
     '-'       '--'
[ENTER YOUR NAME]:
 `))

	defer func() {
		broadcast(conn, "has left the chat!")

		clientsMu.Lock()
		delete(clients, conn)
		delete(clientRooms, conn)
		clientsMu.Unlock()
	}()

	defer conn.Close()

	reader := bufio.NewReader(conn)

	var clientName string

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			return
		}

		clientName = strings.TrimSpace(line)

		if clientName != "" {
			break
		}

		conn.Write([]byte("Name cannot be empty. Try again: "))
	}

	// Client registration
	clientsMu.Lock()
	clients[conn] = clientName
	clientRooms[conn] = "general"
	clientsMu.Unlock()

	conn.Write([]byte("Welcome to TCP chat!\n"))
	conn.Write([]byte("You joined room: general\n"))

	clientsMu.Lock()
	oldMessages := append([]string(nil), history...)
	clientsMu.Unlock()

	for _, msg := range oldMessages {
		conn.Write([]byte(msg + "\n"))
	}
	broadcast(conn, "has joined the chat!")

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("Client disconnected")
			break
		}

		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "/name ") {

			newName := strings.TrimSpace(strings.TrimPrefix(line, "/name "))
			if newName == "" {
				conn.Write([]byte("name can not be empty.\n"))
				continue
			}
			clientsMu.Lock()
			oldName := clients[conn]
			clients[conn] = newName
			clientsMu.Unlock()

			broadcast(conn, "changed their name from "+oldName+" to "+newName)

		} else if strings.HasPrefix(line, "/join ") {

			room := strings.TrimSpace(strings.TrimPrefix(line, "/join "))
			if room == "" {
				conn.Write([]byte("Room name cannot be empty.\n"))
				continue
			}
			clientsMu.Lock()
			oldRoom := clientRooms[conn]
			clientsMu.Unlock()

			broadcast(conn, "has left the "+oldRoom+" room!")

			clientsMu.Lock()
			clientRooms[conn] = room
			clientsMu.Unlock()
			conn.Write([]byte("You joined room: " + room + "\n"))
			broadcast(conn, "has joined the "+room+" room!")

		} else if line != "" {
			broadcast(conn, line)
		}
	}
}
func broadcast(sender net.Conn, message string) {
	clientsMu.Lock()
	defer clientsMu.Unlock()

	senderName := clients[sender]
	senderRoom := clientRooms[sender]

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message = "[" + timestamp + "] " + senderName + ": " + message
	history = append(history, message)
	logFile.WriteString(message + "\n")

	for conn := range clients {
		if conn != sender && clientRooms[conn] == senderRoom {
			conn.Write([]byte(message + "\n"))
		}
	}
}
