package pkg

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// labelledError is an error the driver considers a network error: IsNetworkError looks for the
// "NetworkError" label.
type labelledError struct {
	label string
}

func (e labelledError) Error() string {
	return "labelled error: " + e.label
}

func (e labelledError) HasErrorLabel(label string) bool {
	return label == e.label
}

func TestRetryOnNetworkError(t *testing.T) {

	t.Run("no error", func(t *testing.T) {
		calls := 0
		err := retryOnNetworkError(3, time.Millisecond, func() error {
			calls++
			return nil
		})

		assert.Nil(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("not a network error", func(t *testing.T) {
		calls := 0
		expected := errors.New("not authorized")
		err := retryOnNetworkError(3, time.Millisecond, func() error {
			calls++
			return expected
		})

		assert.Equal(t, expected, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("network error is retried", func(t *testing.T) {
		calls := 0
		err := retryOnNetworkError(3, time.Millisecond, func() error {
			calls++
			if calls == 1 {
				return labelledError{label: "NetworkError"}
			}
			return nil
		})

		assert.Nil(t, err)
		assert.Equal(t, 2, calls)
	})

	t.Run("attempts are limited", func(t *testing.T) {
		calls := 0
		networkErr := labelledError{label: "NetworkError"}
		err := retryOnNetworkError(3, time.Millisecond, func() error {
			calls++
			return networkErr
		})

		assert.Equal(t, networkErr, err)
		assert.Equal(t, 3, calls)
	})
}
