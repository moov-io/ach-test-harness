// generated-from:1707fd7fce48bdd1cbfbbd9efcc7347ad3bdc8b6b8286d28dde59f4d919c4df0 DO NOT REMOVE, DO UPDATE

package service

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/moov-io/base/log"
)

// terminationBuffer is larger than the number of errors that the servers and
// the signal listener can send, so a sender never blocks.
const terminationBuffer = 8

func NewTerminationListener() chan error {
	errs := make(chan error, terminationBuffer)
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- &signalError{sig: <-c}
	}()

	return errs
}

// signalError is a shutdown signal (SIGINT or SIGTERM).
type signalError struct {
	sig os.Signal
}

func (e *signalError) Error() string {
	return e.sig.String()
}

// AwaitTermination blocks until a shutdown signal or a server error arrives.
// It returns nil for a shutdown signal, and the error for a server error.
func AwaitTermination(logger log.Logger, terminationListener chan error) error {
	err := <-terminationListener
	if err == nil {
		return nil
	}

	var sig *signalError
	if errors.As(err, &sig) {
		logger.Info().Logf("Terminated: %v", err)
		return nil
	}

	_ = logger.Fatal().LogErrorf("Terminated: %v", err)
	return fmt.Errorf("terminated: %w", err)
}
