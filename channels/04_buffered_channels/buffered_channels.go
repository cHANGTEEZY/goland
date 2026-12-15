// A buffer allows the channel to hold a fixed number of values before sending blocks.
// This means sending on a buffered channel only blocks when the buffer is full,
// and receiving blocks only when the buffer is empty.

package main

func addEmailsToQueue(emails []string) chan string {

	// intializing channel with buffer len of emails

	emaiilCh := make(chan string, len(emails))

	for _, email := range emails {
		emaiilCh <- email
	}

	return emaiilCh
}
