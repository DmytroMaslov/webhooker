package webservers

type WebServer interface {
	Serve() error
	Shutdown() error
}
