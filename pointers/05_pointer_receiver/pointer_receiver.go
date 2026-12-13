package main

func (e *email) setMessage(newMessage string) {
	if e == nil {
		return
	}

	e.message = newMessage
}

// don't edit below this line

type email struct {
	message     string
	fromAddress string
	toAddress   string
}
