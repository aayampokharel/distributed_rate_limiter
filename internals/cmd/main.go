package main

import (
	conf "aayampokharel/distributed_rate_limiter/internals/config"
	"fmt"
	"log"
)

func main() {
	env := conf.Env{}
	env.Parse()
	_, err := conf.NewValkeyClient(env.ValkeyAddress, env.ValkeyPassword, env.ValkeyDB)
	if err != nil {
		log.Fatalf("FATAL: Redit connection couldnot be setup.%v", err)
	}
	fmt.Println("hello distributed rate limitere project,", env.AppPort)
	// mux := http.NewServeMux()
	// mux.HandleFunc("POST /")
}
