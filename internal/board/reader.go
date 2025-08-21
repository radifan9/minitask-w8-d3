package board

import (
	"fmt"

	"github.com/radifan9/minitask-w8-d3/internal/models"
)

func Reader(messages chan models.BoardMessage) {

	for message := range messages {
		fmt.Printf("Sender : %s\n", message.Sender)
		fmt.Printf("Message : %s\n\n", message.Message)
	}
}
