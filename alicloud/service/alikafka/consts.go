package alikafka

// Local typed constants mirroring alicloud.PayType / alicloud.Status so the
// migrated resource and data-source files (schema defaults, request values,
// wait/retry helpers) are self-contained within the product package and do
// not reverse-import the root alicloud package.

// PayType mirrors alicloud.PayType (common.go).
type PayType string

const (
	PrePaid  = PayType("PrePaid")
	PostPaid = PayType("PostPaid")
)

// Status mirrors alicloud.Status (common.go) for the local service wait/retry
// helpers (WaitForAlikafkaInstance / ConsumerGroup / Topic / SaslUser / SaslAcl).
type Status string

const (
	Creating = Status("Creating")
	Running  = Status("Running")
	Deleted  = Status("Deleted")
)
