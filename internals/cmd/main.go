package main

import (
	conf "aayampokharel/distributed_rate_limiter/internals/config"
	"fmt"
)

func main() {
	env := conf.Env{}
	env.Parse()
	fmt.Println("hello distributed rate limitere project,", env.AppPort)
}
