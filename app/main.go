package main

import (
	"net/http"

	_ "net/http/pprof"

	"github.com/Kostaaa1/twitch/app/cmd"
)

func main() {
	go http.ListenAndServe("localhost:6060", nil)
	cmd.Execute()
}
