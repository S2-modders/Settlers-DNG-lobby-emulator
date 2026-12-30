package lobby

import (
	"s2dnglobby/library"
	"time"
)

var log = library.GetLogger("Lobby")

type ServerStats struct {
	NumUsers int
	LastUID  int
	NumRooms int
	MsgCount int
}

func GetServerStats() *ServerStats {
	return &ServerStats{
		NumUsers: len(users),
		LastUID:  int(userIdCounter.Load()),
		NumRooms: len(servers),
		MsgCount: len(messages),
	}
}

func InitLobby() {
	//go statsPrinter()
	go messageCleaner()

	log.Infoln("Lobby initialized")
}

func statsPrinter() {
	for {
		time.Sleep(10 * time.Second)

		stats := GetServerStats()
		log.Infoln(
			"Connected users:", stats.NumUsers,
			"Last UID:", stats.LastUID,
			"Created rooms:", stats.NumRooms,
		)
	}
}
