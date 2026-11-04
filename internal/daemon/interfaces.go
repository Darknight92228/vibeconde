package daemon

import (
	"github.com/Darknight92228/vibeconde/internal/auth"
	"github.com/Darknight92228/vibeconde/internal/ipc"
)

// ProcessManager abstracts process lifecycle management.
type ProcessManager interface {
	Start() error
	Stop() error
	IsRunning() bool
	PID() int
	Logs(n int) []string
	SetOnStatusChange(callback func(running bool))
	SetOnLogLine(callback func(line string))
}

// Proxy abstracts the HTTP proxy.
type Proxy interface {
	Start() error
	Stop()
	IsRunning() bool
}

// IPCServer abstracts the IPC server.
type IPCServer interface {
	Start() error
	Stop()
	Broadcast(notification *ipc.Notification)
}

// AuthManager abstracts authentication management.
type AuthManager interface {
	Start() error
	Stop()
	AllAccounts() map[auth.ServiceType]*auth.ServiceAccounts
	TotalAccounts() int
	DeleteAccountByEmail(svc auth.ServiceType, identifier string) error
	SetOnAuthChange(callback func())
}

// LoginManager abstracts OAuth login flows.
type LoginManager interface {
	StartLogin(opts auth.LoginOptions) (*auth.LoginResult, error)
	CancelLogin()
}

// Deps holds all daemon dependencies for injection.
type Deps struct {
	ProcessMgr   ProcessManager
	Proxy        Proxy
	IPCServer    IPCServer
	AuthMgr      AuthManager
	LoginMgr     LoginManager
	OnAuthChange func()
}
