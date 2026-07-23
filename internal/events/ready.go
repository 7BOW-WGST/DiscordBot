package events

import (
	"log"

	"github.com/disgoorg/disgo/events"
)

func OnReady(event *events.Ready) {
	log.Println("Zalogowano jako", event.User.Username)
}
