package unlock

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestShortDuration(t *testing.T) {
	cases := map[time.Duration]string{
		30 * time.Second:           "30s",
		90 * time.Second:           "1m30s",
		10 * time.Minute:           "10m",
		2 * time.Hour:              "2h",
		time.Hour + 30*time.Second: "1h0m30s",
		time.Hour + 5*time.Minute:  "1h5m",
	}

	for in, want := range cases {
		assert.Equal(t, want, shortDuration(in), in.String())
	}
}
