package main

type serverCmd struct {
	BindAddress string `default:"localhost:10000" help:"Address that the server should bind to" name:"bind-address"`
}

func (s *serverCmd) Run() error {
	return nil
}
