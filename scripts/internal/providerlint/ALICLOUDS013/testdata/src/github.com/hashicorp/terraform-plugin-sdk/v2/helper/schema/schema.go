package schema

const TypeString = 1

type Schema struct {
	Type              int
	Description       string
	Required          bool
	Optional          bool
	Computed          bool
	RequiredForImport bool
	OptionalForImport bool
}
