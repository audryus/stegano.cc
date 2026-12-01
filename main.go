package main

import (
	"github.com/audryus/steganocc/server"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		server.Module,
		fx.Invoke(server.Start),
	).Run()
}
