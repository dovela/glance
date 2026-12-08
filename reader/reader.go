package reader

// Reader defines the contract for loading, wrapping, navigating, and persisting text books.
type Reader interface {
	Load(path string) error
	SetWidth(width int)
	Current() string
	VisibleLines(count int) []string
	Next() string
	Prev() string
	Move(delta int) string
	First() string
	Last() string
	CurrentPos() int
	TotalLines() int
	Goto(pos int) string
	GetProgress() string
	SaveProgress() error
}
