package schema

type Attribute interface {
	isAttribute()
}

type StringAttribute struct {
	Description string
	Required    bool
	Optional    bool
	Computed    bool
}

func (StringAttribute) isAttribute() {}
