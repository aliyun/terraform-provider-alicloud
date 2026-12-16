package expressconnect

// Local copies of root-package typed constants used by the expressconnect
// product resources (router_interface, physical_connection). The leaf-package
// rule forbids importing the root alicloud package, so the minimal set used
// here is re-declared with identical values.

type Status string

const (
	Active   Status = "Active"
	Inactive Status = "Inactive"
	Idle     Status = "Idle"
	Deleted  Status = "Deleted"
)

type PayType string

const (
	PrePaid  PayType = "PrePaid"
	PostPaid PayType = "PostPaid"
)

type TimeType string

const (
	Month TimeType = "Month"
	Year  TimeType = "Year"
)

const (
	DefaultTimeout       = 120
	DefaultTimeoutMedium = 500
	DefaultLongTimeout   = 1000
)

// RouterType identifiers (extension_vpc.go): used for router_interface
// router_type validation.
type RouterType string

const (
	VRouter = RouterType("VRouter")
	VBR     = RouterType("VBR")
)
