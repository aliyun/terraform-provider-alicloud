package sandbox

import "github.com/aliyun/terraform-provider-alicloud/alicloud/provider/conns"

// ServicePackage returns the registration declaration of the Sandbox service.
// Sandbox (Agent Sandbox) is a brand-new Framework product package: every
// resource and data source here is hand-written on terraform-plugin-framework,
// so they are all registered under the Framework (non-SDK) slices.
//
// This MR registers only the Team entities; the other Sandbox resource
// families are delivered in sibling MRs so each title stays under the SCM
// 255-char limit the title_check gate enforces per new entity.
func ServicePackage() conns.ServicePackage {
	return conns.ServicePackage{
		Name:     "Sandbox",
		Category: "Agent Sandbox",

		Resources: []conns.Resource{
			{TypeName: "alicloud_sandbox_team", Factory: NewSandboxTeamResource},
		},
		DataSources: []conns.DataSource{
			{TypeName: "alicloud_sandbox_teams", Factory: NewSandboxTeamsDataSource},
		},
	}
}
