package main

import (
	"log"
	"strings"

	"github.com/mappu/miqt/qt6/network"
)

// instanceName is the socket a running rot claims, so a second launch adds
// tabs to it instead of opening another window.
const instanceName = "rot-instance"

// connectInstance hands paths to a running rot, if there is one.
func connectInstance(paths []string) bool {
	socket := network.NewQLocalSocket()
	socket.ConnectToServerWithName(instanceName)
	if !socket.WaitForConnectedWithMsecs(300) {
		return false
	}
	socket.Write2([]byte(strings.Join(paths, "\n")))
	socket.WaitForBytesWritten(300)
	return true
}

// listenInstance claims the instance socket and opens what later launches
// send through it.
func (a *app) listenInstance() *network.QLocalServer {
	// No other instance answered, so any socket left behind is stale.
	network.QLocalServer_RemoveServer(instanceName)
	server := network.NewQLocalServer2(a.win.QObject)
	if !server.Listen(instanceName) {
		log.Printf("single instance: %v", server.ErrorString())
		return nil
	}
	server.OnNewConnection(func() { a.acceptInstance(server) })
	return server
}

// acceptInstance reads the paths a second launch sent.
func (a *app) acceptInstance(server *network.QLocalServer) {
	conn := server.NextPendingConnection()
	if conn == nil {
		return
	}
	// The paths may already be waiting: readyRead only fires for data that
	// arrives after the handler is connected.
	read := func() {
		data := conn.ReadAll()
		var paths []string
		for line := range strings.SplitSeq(string(data), "\n") {
			if line != "" {
				paths = append(paths, line)
			}
		}
		if len(paths) == 0 {
			return
		}
		a.showRejected(a.openPaths(paths))
		a.win.Raise()
		a.win.ActivateWindow()
	}
	conn.OnReadyRead(read)
	// A launch that already wrote before this handler was connected leaves
	// the data waiting, and readyRead will not fire for it again.
	if conn.WaitForReadyRead(200) {
		read()
	}
	conn.OnDisconnected(func() { conn.DeleteLater() })
}
