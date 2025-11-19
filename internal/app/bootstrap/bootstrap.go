// Package bootstrap loads the necessary config
package bootstrap

import (
	"log"

	"github.com/SyafaHadyan/hanashi/internal/app/chat/handler"
	"github.com/SyafaHadyan/hanashi/internal/app/chat/interface/tcp"
	"github.com/SyafaHadyan/hanashi/internal/infra/env"
)

func Start() {
	log.Println("starting app")

	config := env.New()

	chatHandler := handler.New(config)

	log.Println("app started")

	tcp.NewChat(config, chatHandler)
}
