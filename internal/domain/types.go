package domain

type Metadata struct {
	Artist string
	Title  string
	Genre  string
	Year   string
}

type FileItem struct {
	Path              string
	Name              string
	Selected          bool
	Suggested         bool
	Meta              Metadata
	HasAlbumArt       bool // true if tags contain attached picture (e.g. album art)
	AIError           string
	WebSuggestion     string // title suggestion from web lookup, if any
	WebSuggestionYear string // year suggestion from web lookup, if any
	WebLookupError    string // error from last web lookup attempt
	WebLookupTried    bool   // true after user triggered web lookup at least once
}
