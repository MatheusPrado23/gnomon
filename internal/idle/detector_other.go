//go:build !windows

package idle

import "time"

// noInputDetector is the detector outside Windows, where the app does not
// run: it never reports idle time.
type noInputDetector struct{}

// NewSystemDetector returns a Detector that always reports no idle time,
// since only Windows is supported.
func NewSystemDetector() Detector {
	return noInputDetector{}
}

// IdleDuration always returns 0.
func (noInputDetector) IdleDuration() (time.Duration, error) {
	return 0, nil
}
