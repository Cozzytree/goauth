package emailpassword

import "time"

const (
	defaultMinPasswordLen  = 8
	defaultMaxPasswordLen  = 128
	defaultVerificationTTL = 24 * time.Hour
	passwordResetTTL       = 1 * time.Hour
	emailChangeTTL         = 1 * time.Hour
	tokenByteLen           = 32
)
