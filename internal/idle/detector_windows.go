//go:build windows

package idle

import (
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// lastInputInfo mirrors the Win32 LASTINPUTINFO struct.
type lastInputInfo struct {
	cbSize uint32
	dwTime uint32
}

// systemDetector reads the last input time with user32 GetLastInputInfo and
// compares it with kernel32 GetTickCount. Both are 32-bit millisecond tick
// counts, subtracted by idleFromTicks.
type systemDetector struct {
	getLastInputInfo *windows.LazyProc
	getTickCount     *windows.LazyProc
}

// NewSystemDetector returns the Windows Detector. The DLLs are loaded lazily,
// on the first call to IdleDuration.
func NewSystemDetector() Detector {
	return &systemDetector{
		getLastInputInfo: windows.NewLazySystemDLL("user32.dll").NewProc("GetLastInputInfo"),
		getTickCount:     windows.NewLazySystemDLL("kernel32.dll").NewProc("GetTickCount"),
	}
}

// IdleDuration returns the time since the last keyboard or mouse input in
// the current session.
func (d *systemDetector) IdleDuration() (time.Duration, error) {
	// LazyProc.Call panics when the procedure cannot be found; Find turns
	// that into an error.
	for _, p := range []*windows.LazyProc{d.getLastInputInfo, d.getTickCount} {
		if err := p.Find(); err != nil {
			return 0, fmt.Errorf("idle duration: %w", err)
		}
	}

	info := lastInputInfo{cbSize: uint32(unsafe.Sizeof(lastInputInfo{}))}
	ok, _, callErr := d.getLastInputInfo.Call(uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 0, fmt.Errorf("idle duration: GetLastInputInfo: %w", callErr)
	}
	now, _, _ := d.getTickCount.Call()
	return idleFromTicks(uint32(now), info.dwTime), nil
}
