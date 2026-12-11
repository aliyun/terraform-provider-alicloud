package identityschema

type Attribute interface {
	isAttribute()
}

type StringAttribute struct {
	Description       string
	Required          bool
	Optional          bool
	Computed          bool
	RequiredForImport bool
	OptionalForImport bool
}

func (StringAttribute) isAttribute() {}
