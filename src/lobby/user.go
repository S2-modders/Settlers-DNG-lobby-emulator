package lobby

import (
	"net"
	"sync"
	"sync/atomic"
)

type Account struct {
	Name string
	//Password string
	//Cdkey []byte
	//Keypool int
	//Patchlevel int

	Connection *net.TCPConn
	Uid        uint32

	ObsUserLogin  bool
	ObsGlobalChat bool
	ObsServerList bool

	JoinedServer *Server
}

var users = make(map[*net.TCPConn]*Account)
var userIdCounter atomic.Uint32
var usersLock sync.RWMutex

func AddUser(user *Account) {
	id := userIdCounter.Add(1)
	user.Uid = id

	usersLock.Lock()
	users[user.Connection] = user
	usersLock.Unlock()
}

func RemoveUser(conn *net.TCPConn) {
	usersLock.Lock()
	delete(users, conn)
	usersLock.Unlock()
}

func GetUser(conn *net.TCPConn) (*Account, bool) {
	usersLock.RLock()
	val, ok := users[conn]
	usersLock.RUnlock()

	return val, ok
}

func GetAllUsers() map[*net.TCPConn]*Account {
	return users
}
