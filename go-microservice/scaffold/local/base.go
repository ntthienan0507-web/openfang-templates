package local

import (
	"os"
	"strings"
	"time"

	"gitlab.com/btaskee/go-services-model-v2/globalConstant"
)

var (
	isoCode  string
	timeZone *time.Location
)

func init() {
	// ISO code from env, default VN
	isoCode = globalConstant.ISO_CODE_VN
	if i := os.Getenv("ISO_CODE"); i != "" {
		isoCode = strings.ToUpper(strings.TrimSpace(i))
	}

	// Timezone — default to Asia/Ho_Chi_Minh; override via TZ env var.
	// TODO: If your service uses the lib package for timezone lookup, import it:
	//   "{{MODULE}}/lib"
	//   timeZone = lib.GetTimeZone(isoCode)
	tzName := "Asia/Ho_Chi_Minh"
	if tz := os.Getenv("TZ"); tz != "" {
		tzName = tz
	}
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		loc = time.UTC
	}
	timeZone = loc
}

// GetISOCode returns the ISO code from environment or defaults to VN
func GetISOCode() string {
	return isoCode
}

// GetTimeZone returns the time zone location
func GetTimeZone() *time.Location {
	return timeZone
}
