package main

import (
	"github.com/mukkss/CodeGraph_CLI/cmd"
	"github.com/mukkss/CodeGraph_CLI/internal/logger"
)

func main() {
	logger.Init()
	cmd.Execute()
}