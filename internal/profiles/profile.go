package profiles

type Profile struct {
	UserID      int64
	DisplayName string
	Bio         string
	City        string
	Languages   []string // ISO-ish codes, e.g. "en"
	Interests   []string // free-text names, e.g. "hiking"
}
