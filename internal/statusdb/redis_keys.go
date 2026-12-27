package statusdb

// Redis key prefixes recovered from the deployed status/auth binaries.
const (
	OpenVPNStartPrefix  = "ovl:openvpn:start:"
	UserKeyPrefix       = "user:"
	UserRadiusKeyPrefix = "user-radius:"
	UserDuplicatePrefix = "user-dup:"
	OnlineIDPrefix      = "on-id:"
	DownUserPrefix      = "down-user:"
	OnlinePrefix        = "on:"
)

func UserKey(profile string) string          { return UserKeyPrefix + profile }
func UserRadiusKey(profile string) string    { return UserRadiusKeyPrefix + profile }
func UserDuplicateKey(profile string) string { return UserDuplicatePrefix + profile }
func OnlineIDKey(profile string) string      { return OnlineIDPrefix + profile }
func DownUserKey(profile string) string      { return DownUserPrefix + profile }
func OnlineKey(profile string) string        { return OnlinePrefix + profile }
func OpenVPNStartKey(member string) string   { return OpenVPNStartPrefix + member }
