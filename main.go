package main

import (
	"log"

	"github.com/fausttech/ichinyo/runner"
)

func checkErr(err error) {
	if err != nil {
		log.Fatalln(err)
		return
	}
}

func main() {
	cfg, err := runner.ReadConfig("./data/demo.jsonnet")
	checkErr(err)

	run := runner.Run(cfg)
	checkErr(run)
}
