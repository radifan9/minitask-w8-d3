package models

type BoardMessage struct {
	Sender  string
	Message string
}

func NewBoardMessage(sender, message string) BoardMessage {
	return BoardMessage{
		Sender:  sender,
		Message: message,
	}
}
