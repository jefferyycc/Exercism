package robotname

import (
	"fmt"
	"math/rand"
)

const nameCount = 26 * 26 * 1000

var (
	// In concurrent production use, protect this registry with a mutex.
	usedNames = make(map[int]struct{})
)

// Robot is a remote-controlled robot with a unique name.
type Robot struct {
	name string
}

// Name returns the robot's name, assigning a new unique name if needed.
func (r *Robot) Name() (string, error) {
	if r.name != "" {
		return r.name, nil
	}
	if len(usedNames) == nameCount {
		return "", fmt.Errorf("all robot names have been used")
	}

	start := rand.Intn(nameCount)
	for offset := 0; offset < nameCount; offset++ {
		id := (start + offset) % nameCount
		if _, taken := usedNames[id]; taken {
			continue
		}

		usedNames[id] = struct{}{}
		letters := id / 1000
		digits := id % 1000
		r.name = fmt.Sprintf("%c%c%03d", 'A'+letters/26, 'A'+letters%26, digits)
		return r.name, nil
	}

	return "", fmt.Errorf("all robot names have been used")
}

// Reset clears the robot's name. Its previous name remains unavailable.
func (r *Robot) Reset() {
	r.name = ""
}
