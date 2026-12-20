package main

import (
	"fmt"
)

func (a *analytics) handleEmailBounce(em email) error {
	updateErr := em.recipient.updateStatus(em.status)

	if updateErr != nil {
		return fmt.Errorf("error updating user status: %w", updateErr)
	}

	statusErr := a.track(em.status)

	if statusErr != nil {
		return fmt.Errorf("error tracking user bounce: %w", statusErr)
	}

	return nil
}
