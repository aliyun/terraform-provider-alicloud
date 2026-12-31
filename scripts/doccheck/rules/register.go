package rules

import "github.com/aliyun/terraform-provider-alicloud/scripts/doccheck"

// Register adds the migrated documentation checks to reg in their stable
// reporting order.
func Register(reg *doccheck.Registry) error {
	return reg.Register(
		Content{},
		NoteAttachment{},
		InlineCode{},
		DocValue{},
		&AvailableSince{},
	)
}
