# net-cat

### Objectives

This project consists of recreating **NetCat in a Server-Client Architecture** that can run in server mode on a specified port, listening for incoming connections. It can be used in client mode to connect to a specified port and transmit information to the server.

- NetCat (`nc`) is a command-line utility that reads and writes data across network connections using TCP or UDP.
- To see more information about NetCat, inspect the manual: `man nc`.

Your project must work in a similar way to the original NetCat. In other words, you must create a group chat.

The project must have the following features:

- TCP connection between server and multiple clients (one-to-many).
- A name requirement for the client.
- Control connection quantity.
- Clients must be able to send messages to the chat.
- Do not broadcast empty messages from a client.
- Messages must be identified by the time they were sent and the username of who sent the message.
- If a client joins the chat, all previous messages must be uploaded to the new client.
- If a client connects to the server, the other clients must be informed.
- If a client exits the chat, the other clients must be informed.
- All clients must receive messages sent by other clients in the same chat room.
- If a client leaves the chat, the other clients must not disconnect.
- If no port is specified, the default port is 8989.

### Instructions

- Your project must be written in **Go**.
- Start a TCP server, listen and accept connections.
- Your project must have goroutines.
- Your project must have channels or mutexes.
- Maximum 10 connections.
- The code must respect good programming practices.
- It is recommended to have test files for unit testing both server and client connections.
- You must handle errors from both server and client sides.

### Allowed Packages

- io
- log
- os
- fmt
- net
- sync
- time
- bufio
- errors
- strings
- reflect

For the Terminal UI, the permitted package is:

- [gocui](https://github.com/jroimartin/gocui)

### Usage

**Start the server using the default port (8989):**

```console
$ go run .
Listening on port 8989
```

**Start using a custom port:**

```console
$ go run . 2525
Listening on port 2525
```

**Alternatively, specify the port using `-p`:**

```console
$ go run . -p 2525
Listening on port 2525
```

**Enable verbose mode:**

```console
$ go run . -v
Verbose mode enabled
```

**Start the Terminal UI:**

```console
$ go run . -tui
```

**Connect a client:**

```console
$ nc localhost 8989
```

**Available options:**

- `-p`: Specify the server port.
- `-v`: Enable verbose mode.
- `-tui`: Start the Terminal UI.

### Client Connection

When a connection is received, the server responds with a Linux logo and asks for the client's name.

```console
$ nc localhost 8989

Welcome to TCP-Chat!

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
  |_| ".        |\dS"qML
  |    `.       | `' \Zq
 _)      \.___.,|     .'
 \____   )MMMMMP|   .'
     `-'       `--'

[ENTER YOUR NAME]:
```

### Chat Commands

Clients can use these commands:

- `/name newname` — Change their username.
- `/join roomname` — Join another chat room.

### Bonus

- Clients can change their names.
- The chat group is informed when a client changes their name.
- Creating more than one group chat.
- Implementing additional NetCat flags.
- Terminal UI using the permitted `gocui` package.
- Saving all chat logs into a file (`chat.log`).

### What You Will Learn

- Manipulation of structures.
- NetCat.
- TCP/UDP.
  - TCP/UDP connections.
  - TCP/UDP sockets.
- Go concurrency.
  - Channels.
  - Goroutines.
- Mutexes.
- IP addresses and ports.