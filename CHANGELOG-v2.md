## 2.9.0 (January 2, 2027)

NOTES:

- The new Terraform Actions require Terraform 1.14 or later.
- Use `chart_namespace_name` instead of `namespace_name` on `alicloud_cr_chart_namespace`, and `ssl_vpn_client_cert_name` instead of `name` on `alicloud_ssl_vpn_client_cert`.
- Use `acl_uuid` to identify the target policy on `alicloud_cloud_firewall_vpc_firewall_control_policy_order`. The `old_order` argument is deprecated.
- Changing `description` on `alicloud_alikafka_instance_allowed_ip_attachment` forces replacement.
- On `alicloud_threat_detection_check_config`, omitting `selected_checks` preserves the current selection. Set `clear_selected_checks = true` to clear it explicitly.

FEATURES:

- **New Resource:** `alicloud_apig_consumer`
- **New Resource:** `alicloud_apig_consumer_authorization_rule`
- **New Resource:** `alicloud_apig_consumer_group_consumer`
- **New Resource:** `alicloud_apig_gateway_elastic_policy`
- **New Resource:** `alicloud_apig_gateway_feature`
- **New Resource:** `alicloud_apig_gateway_quota_rule`
- **New Resource:** `alicloud_auto_scaling_alarm_task`
- **New Resource:** `alicloud_bastionhost_policy`
- **New Resource:** `alicloud_bss_open_api_fund_account_alarm`
- **New Resource:** `alicloud_cdn_preload_object_cache`
- **New Resource:** `alicloud_cr_private_link_endpoint_service`
- **New Resource:** `alicloud_eci_data_cache`
- **New Resource:** `alicloud_ecs_instance_public_ip_to_eip`
- **New Resource:** `alicloud_ecs_service_settings`
- **New Resource:** `alicloud_eflo_vcc_grant_rule`
- **New Resource:** `alicloud_epg_egress_proxy_configuration`
- **New Resource:** `alicloud_epg_egress_proxy_configuration_rule_group_attachment`
- **New Resource:** `alicloud_epg_egress_proxy_gateway`
- **New Resource:** `alicloud_epg_egress_proxy_rule`
- **New Resource:** `alicloud_epg_egress_proxy_rule_group`
- **New Resource:** `alicloud_esa_edge_container_app_image_secret`
- **New Resource:** `alicloud_esa_routine_environment_variables`
- **New Resource:** `alicloud_esa_user_waf_ruleset`
- **New Resource:** `alicloud_hbr_snapshot_expire_time`
- **New Resource:** `alicloud_kvstore_parameter_group`
- **New Resource:** `alicloud_live_live_a_i_studio`
- **New Resource:** `alicloud_live_live_a_i_subtitle`
- **New Resource:** `alicloud_live_live_snapshot_notify_config`
- **New Resource:** `alicloud_live_playlist`
- **New Resource:** `alicloud_live_record_notify_config`
- **New Resource:** `alicloud_nas_agentic_space`
- **New Resource:** `alicloud_pai_resource_group`
- **New Resource:** `alicloud_pai_resource_log`
- **New Resource:** `alicloud_pai_workspace_dataset_job_config`
- **New Resource:** `alicloud_pai_workspace_image`
- **New Resource:** `alicloud_pai_workspace_permission`
- **New Resource:** `alicloud_pai_workspace_resource`
- **New Resource:** `alicloud_polardb_license_order`
- **New Resource:** `alicloud_pvtz_custom_line`
- **New Resource:** `alicloud_sls_consumer_group`
- **New Resource:** `alicloud_ssl_certificates_service_warehouse`
- **New Resource:** `alicloud_threat_detection_product`
- **New Resource:** `alicloud_threat_detection_unknown_threat_detect_strategy`
- **New Resource:** `alicloud_threat_detection_vendor`
- **New Resource:** `alicloud_threat_detection_vul_auto_config`
- **New Resource:** `alicloud_threat_detection_web_lock_bind`
- **New Data Source:** `alicloud_apig_consumer_authorization_rules`
- **New Data Source:** `alicloud_apig_consumers`
- **New Data Source:** `alicloud_apig_gateway_elastic_policy`
- **New Data Source:** `alicloud_apig_gateway_features`
- **New Data Source:** `alicloud_apig_gateway_quota_rules`
- **New Data Source:** `alicloud_apig_policy_class`
- **New Data Source:** `alicloud_bastionhost_policies`
- **New Data Source:** `alicloud_bss_open_api_fund_account_alarm`
- **New Data Source:** `alicloud_cas_server_certificate` (alias for `alicloud_ssl_certificates_service_pca_server_certificate`)
- **New Data Source:** `alicloud_cdn_preload_object_caches`
- **New Data Source:** `alicloud_cen_cen_vpc_related_transit_router_attachment`
- **New Data Source:** `alicloud_cms_alert_metric`
- **New Data Source:** `alicloud_cr_private_link_endpoint_services`
- **New Data Source:** `alicloud_ebs_list_replica_edge_supported`
- **New Data Source:** `alicloud_eci_data_cache`
- **New Data Source:** `alicloud_eflo_er_route_entries`
- **New Data Source:** `alicloud_epg_egress_proxy_configurations`
- **New Data Source:** `alicloud_epg_egress_proxy_gateways`
- **New Data Source:** `alicloud_epg_egress_proxy_rule_groups`
- **New Data Source:** `alicloud_esa_error_pages_redirect_rules` ([#11658](https://github.com/aliyun/terraform-provider-alicloud/pull/11658))
- **New Data Source:** `alicloud_esa_routine_environment_variables`
- **New Data Source:** `alicloud_esa_user_waf_rulesets`
- **New Data Source:** `alicloud_esa_waiting_room_preview_page`
- **New Data Source:** `alicloud_ess_scaling_activities`
- **New Data Source:** `alicloud_kvstore_parameter_groups`
- **New Data Source:** `alicloud_live_playlist`
- **New Data Source:** `alicloud_max_compute_function`
- **New Data Source:** `alicloud_nas_agentic_spaces`
- **New Data Source:** `alicloud_pai_llm_trace_evaluation_templates`
- **New Data Source:** `alicloud_polardb_license_orders`
- **New Data Source:** `alicloud_rds_db_instance_i_p_array`
- **New Data Source:** `alicloud_ssl_certificates_service_pca_server_certificate`
- **New Data Source:** `alicloud_threat_detection_incident_investigation`
- **New Data Source:** `alicloud_threat_detection_normalization_rule_version`
- **New Data Source:** `alicloud_threat_detection_products`
- **New Data Source:** `alicloud_threat_detection_vendors`
- **New Action:** `alicloud_adb_db_cluster_lake_version_ssl_certificate_renew`
- **New Action:** `alicloud_ecs_system_event_modify_attribute`
- **New Action:** `alicloud_msc_sub_contact_verification_message`
- **New Action:** `alicloud_ros_import_stacks_to_stack_group`

ENHANCEMENTS:

- Support `force_delete` on `alicloud_alikafka_instance` and `alicloud_realtime_compute_vvp_instance`. When explicitly enabled, deletion unsubscribes a prepaid Kafka instance or converts an eligible subscription workspace to pay-as-you-go before releasing it.
- Support `force_delete` for subscription instances of AnalyticDB for MySQL Lakehouse Edition, GPDB, MongoDB, Redis, Tair, RDS disaster recovery, Simple Application Server, SLB and EIP.
- Support routing controller sizing and cluster conversion settings on `alicloud_adb_db_cluster_lake_version`. Expose the SSL endpoint and certificate expiration time.
- Support auto-renewal settings on APIG gateways and payment and storage pool settings on PolarDB-X instances.
- Support topic replication and minimum in-sync replica settings on ApsaraMQ for Kafka.
- Support automatic runtime upgrades in ACK node pool management policies and in-place updates to EBS disk pool automatic expansion settings.
- Support `queue_pair_number` for RDMA network interfaces and allow updates to `network_interface_traffic_mode` on `alicloud_ecs_network_interface` ([#11684](https://github.com/aliyun/terraform-provider-alicloud/pull/11684)).
- Support OSS output delivery, resource groups and working directories for ECS invocations. Expose image, source disk and IOPS information on ECS disks.
- Expose installation conditions on `alicloud_cms_addon_release` and support `call_source` on `alicloud_cms_alert_rule_v2`.
- Support tags on Config aggregators, snapshot delivery settings on Config deliveries and evaluation triggers on Config rules.
- Support Agentic file systems on NAS access points and automatic refresh settings on NAS data flows.
- Support inline servers on NLB server groups, custom lines on PrivateZone records and IP version filters on VPC route target groups.
- Support RAM password expiration for initial passwords and risk password interception for API calls.
- Support SQL Server managed certificates and expose the current minor engine version on RDS instances.
- Support template IDs on ROS stacks and resource groups and validation options on ROS templates.
- Support ingestion processors and sharding policies on SLS log and metric stores, index TTL and telemetry configurations for Logtail.
- Support consumer group grants, endpoint security groups and plaintext plugin configuration on APIG. Read policy attachments on import and allow separate attachment resources to manage additional targets.
- Support API visibility, signature methods, backend parameters and response examples on `alicloud_api_gateway_api`.
- Support IP version affinity and in-place IPv6 updates on ALB server groups, multi-region ECMP on CEN transit router route tables and cross-account grants through `child_instance_owner_id`.
- Support service zones and service modes on Cloud Firewall NAT firewalls, website protection settings on Anti-DDoS Pro domains and rule positioning on ESA WAF rules.
- Support alert periods and selectors in CMS metric rule templates, inactive intervals for process alerts and agent installation and event subscription settings for dynamic tag groups.
- Support `origin_target_id` on CloudSSO access assignments and access configuration provisioning. Expose additional user attributes on CloudSSO users and the corresponding data source.
- Support disabling ECS activation codes and specifying command content encoding. Add resource group support for ECS activations, commands and prefix lists, and image, security and import options for image pipelines.
- Support tags on ECD network packages and expose billing and directory types. Expose the default PAI workspace ID and support `server_certificate_name` on SLB server certificates.
- Support `enable_automatic_rotation` and `key_storage_mechanism` on KMS keys and expose the billing type.
- Support deletion protection, user data and reboot options on RDS Custom instances. Manage deployment set membership with `rc_instance_ids`.
- Support coupons, order types and endpoint types on Tair instances. Allow in-place changes to ESSD storage size and performance level.
- Support templates, resource imports, parallelism and tags on ROS change sets.
- Support Resource Directory account IDs on Security Center resources, conditional asset binding updates and language selection for data set records.

BUG FIXES:

- Wait for CMS add-on installation and integration policy deletion to complete. Avoid spurious changes when the API returns an empty IP match rule while preserving explicitly configured empty blocks.
- Suppress capacity drift for NAS file systems of storage type `Capacity` and ignore ordering differences in access point secondary group IDs.
- Refresh Redis bandwidth from intranet attributes and send the selected data node IDs when scaling down PolarDB-X storage nodes.
- Wait for RDS storage and instance class changes to become visible and reconcile PostgreSQL TDE keys after updates.
- Avoid clearing unchanged optional fields when updating Realtime Compute SQL files. Ignore server-generated timestamps in Logtail configurations.
- Report permission errors when importing an inaccessible VPC and return endpoint errors instead of panicking on SLB listeners.
- Avoid spurious APIG policy changes caused by JSON formatting. Allow policy attachments without an environment ID for environment-independent targets.
- Retry API Gateway group deletion while dependencies are being released and correct pagination for Cloud Firewall NAT firewall queries.
- Reconcile PolarDB endpoint configuration after updates and pass the cluster ID when updating MSE engine namespaces.
- Preserve large IDs on Security Center unknown threat detection strategies and normalize ESA WAF ruleset status values.

## 2.8.0 (December 23, 2026)

NOTES:

- The write-only password arguments for `alicloud_direct_mail_mail_address` require Terraform 1.11 or later. Set `password_wo` together with `password_wo_version` and increment the version whenever the password changes.
- The `env` argument of `alicloud_cdn_domain_new` is deprecated. The CDN API no longer uses it.
- Changing `security_group_ids` on `alicloud_alb_load_balancer` or `gdn_version` on `alicloud_polardb_global_database_network` forces replacement.

FEATURES:

- **New Resource:** `alicloud_apig_operation`
- **New Resource:** `alicloud_apig_plugin_attachment`
- **New Resource:** `alicloud_cms_cloud_resource`
- **New Resource:** `alicloud_cms_entity_store`
- **New Resource:** `alicloud_cms_maintain_window`
- **New Resource:** `alicloud_ebs_disk_pool`
- **New Resource:** `alicloud_ecs_diagnostic_report`
- **New Resource:** `alicloud_ga_resource_attachment`
- **New Resource:** `alicloud_ims_external_application`
- **New Resource:** `alicloud_live_private_line`
- **New Resource:** `alicloud_log_saved_search`
- **New Resource:** `alicloud_pai_workspace_config`
- **New Resource:** `alicloud_pai_workspace_default_workspace`
- **New Resource:** `alicloud_pai_workspace_product`
- **New Resource:** `alicloud_polardb_cross_cloud`
- **New Resource:** `alicloud_ram_mfa_device`
- **New Resource:** `alicloud_sls_dashboard`
- **New Resource:** `alicloud_sls_ingest_processor`
- **New Resource:** `alicloud_sls_service`
- **New Resource:** `alicloud_sls_store_view`
- **New Resource:** `alicloud_threat_detection_custom_check_item`
- **New Resource:** `alicloud_threat_detection_data_set`
- **New Resource:** `alicloud_threat_detection_data_set_record`
- **New Resource:** `alicloud_threat_detection_data_storage`
- **New Resource:** `alicloud_threat_detection_detection_rule`
- **New Resource:** `alicloud_threat_detection_normalization_rule`
- **New Resource:** `alicloud_threat_detection_playbook`
- **New Resource:** `alicloud_threat_detection_response_rule`
- **New Data Source:** `alicloud_apig_operations`
- **New Data Source:** `alicloud_apig_plugin_attachments`
- **New Data Source:** `alicloud_app_streaming_apps`
- **New Data Source:** `alicloud_cms_alert_metric_groups`
- **New Data Source:** `alicloud_ebs_disk_pools`
- **New Data Source:** `alicloud_log_saved_searches`
- **New Data Source:** `alicloud_max_compute_job`
- **New Data Source:** `alicloud_polardb_cross_cloud_levels`
- **New Data Source:** `alicloud_polardb_cross_cloud_region_mappings`
- **New Data Source:** `alicloud_polardb_cross_cloud_regions`
- **New Data Source:** `alicloud_ram_mfa_devices`
- **New Data Source:** `alicloud_threat_detection_custom_check_items`
- **New Data Source:** `alicloud_threat_detection_data_set_records`
- **New Data Source:** `alicloud_threat_detection_data_sets`
- **New Data Source:** `alicloud_threat_detection_data_storages`
- **New Data Source:** `alicloud_threat_detection_detection_rules`
- **New Data Source:** `alicloud_threat_detection_normalization_rules`
- **New Data Source:** `alicloud_threat_detection_playbooks`
- **New Data Source:** `alicloud_threat_detection_response_rules`

ENHANCEMENTS:

- Support `disable_internet` on API Gateway APIs, security group authorization rules on APIG sources and `use_socks5_proxy` on APIG services.
- Support `config_set_id` and write-only passwords for Direct Mail addresses.
- Support `cloud_essd_xc0` system disks in ACK node pools and `cloud_agentic_disk` with `storage_cluster_id` on ECS disks.
- Add network interface traffic settings and security options to launch templates, time-division elasticity assurances to ECS and group, type and affinity settings to deployment sets.
- Support resource groups for dedicated host clusters and Container Registry chart repositories. Expose service management status for security groups.
- Support lifecycle hook names and status in ESS, and organization, group, owner, remark and lock settings for ECD users. Expose the zone of ECD NAS file systems.
- Support IP versions in ingress and egress rules for VPC traffic mirror filters and firewall VPC settings for Cloud Firewall CEN firewalls.
- Support security groups and resource retention for ALB, ECI backends in SLB server groups and listener protocols for SLB rules.
- Support destination regions in CEN route maps and additional transit router query filters. Expose more bandwidth and multicast domain details.
- Support automatic allocation for PrivateLink endpoint service resources and update endpoint connection bandwidth limits.
- Support CloudSSO password reset controls, RAM role console login, SAML signing algorithms and user management of service credentials.
- Support global domain names and GDN versions for PolarDB global database networks and zone selection for RDS custom disk attachments.
- Add Resource Directory settings to OOS service settings, CloudMonitor group IDs to OOS application groups and Resource Directory mode to HBR cross-account backups.
- Add clone types, model parameter sizes and model version distillation settings to PAI workspaces.
- Support Log Service project recycle bins, RocketMQ account remarks and LITE topic expiration.
- Support automatic IP list updates with `auto_confirm_ip_list` in `alicloud_esa_origin_protection`. You cannot enable it together with `origin_converge`.
- Support site IDs for ESA pages and assets for ESA routines. Expose client CA certificate serial numbers and SHA-256 fingerprints.
- Support platform selection for Security Center client file protection.

BUG FIXES:

- Avoid sending duplicate Resource Manager account creation requests after ambiguous failures. Bound retries for saved queries.
- Prevent recurring diffs for intranet ALB zone mappings and unnecessary KMS instance replacement when comparing zones and vSwitches. Detect removed entries.
- Correct CDN SSL certificate updates and omit the index flag for nested Table Store search fields.
- Retry transient Log Service errors when configuring Function Compute logs, and handle CEN instance detachment retries.
- Report HBR NAS backup cleanup failures and suppress equivalent restore job timestamps.
- Handle missing PrivateLink endpoint services and GA resource attachments during deletion. Validate GA bandwidth package attachment IDs.
- Stop retrying terminal ECS network interface attachment errors and explain how to rebind SLB listeners before deleting a certificate.
- Avoid submitting empty module lists in batch pricing requests.

## 2.7.0 (December 17, 2026)

NOTES:

- Grant `apigateway:DescribeAppSecurity` before upgrading if you manage `alicloud_api_gateway_app`. Refreshing an app now reads `app_key`, `app_secret` and `app_code` into Terraform state. Restrict access to the state file.
- Destroying an unexpired Elasticsearch subscription now requests a refund and immediate release through the BSS `RefundInstance` API. Grant permission to call this API and back up your data before destroying the instance.
- ALB listeners now require an `idle_timeout` of 1 to 600 seconds. NLB server groups now allow a `connection_drain_timeout` of up to 3600 seconds.
- Check existing HA VIP descriptions against the new limit of 1 to 255 characters. ROS stack instance resources and queries now validate `stack_group_name` before sending a request.

FEATURES:

- **New Resource:** `alicloud_alb_server_group_attachment`
- **New Resource:** `alicloud_bailian_api_key`
- **New Resource:** `alicloud_bailian_model_permission`
- **New Resource:** `alicloud_bailian_workspace`
- **New Resource:** `alicloud_bailian_workspace_member`
- **New Resource:** `alicloud_cen_transit_router_service`
- **New Resource:** `alicloud_cms_alert_webhook`
- **New Resource:** `alicloud_cms_subscription`
- **New Resource:** `alicloud_dlf_next_permission`
- **New Resource:** `alicloud_dlf_next_vpc_config`
- **New Resource:** `alicloud_hsm_cluster`
- **New Resource:** `alicloud_polardb_knowledge_base`
- **New Resource:** `alicloud_polardb_network_channel`
- **New Resource:** `alicloud_realtime_compute_custom_role`
- **New Resource:** `alicloud_sandbox_team`
- **New Resource:** `alicloud_wafv3_defense_resource_log_status`
- **New Data Source:** `alicloud_bss_open_api_account_bill`
- **New Data Source:** `alicloud_bss_open_api_instance_bill`
- **New Data Source:** `alicloud_cdn_domain_verify_data`
- **New Data Source:** `alicloud_dlf_next_permissions`
- **New Data Source:** `alicloud_dlf_next_vpc_configs`
- **New Data Source:** `alicloud_hbr_protected_resource_snapshots`
- **New Data Source:** `alicloud_hbr_protected_resources`
- **New Data Source:** `alicloud_hsm_clusters`
- **New Data Source:** `alicloud_hsm_instances`
- **New Data Source:** `alicloud_polardb_knowledge_bases`
- **New Data Source:** `alicloud_privatelink_vpc_endpoint_service_zones`
- **New Data Source:** `alicloud_realtime_compute_custom_roles`
- **New Data Source:** `alicloud_sandbox_teams`
- **New Data Source:** `alicloud_ssl_certificates_service_pca_certificate_private_key`
- **New Data Source:** `alicloud_wafv3_defense_resource_log_statuses`
- **New Data Source:** `alicloud_wafv3_defense_resources`

ENHANCEMENTS:

- Chain multiple `assume_role` blocks in declaration order. Each role uses the session credentials from the previous role.
- Support column masking in DLF permissions, domain ownership verification before CDN domain creation and user ARNs for PrivateLink endpoint services.
- Support `append_mode` for CMS metric rule templates and export `response_plan_id` from CMS event notification policies.
- Support scheduled backups for Redis Tair, MongoDB restores from a backup set, CPFS restores in HBR and SelectDB destinations for DTS.
- Support CPFS sources in HBR policy bindings and the `force` option when deleting CEN transit router peer attachments.
- Support resource groups for Cloud Connect Networks and DTS synchronization jobs, and tags for DTS synchronization jobs.
- Support incremental delete marker replication for OSS buckets, template version rotation in ROS and data redundancy settings for Log Service projects.
- Support `deletion_policy` for ClickHouse Enterprise Edition accounts and in-place changes to Lindorm auto-renewal.
- Allow omitting `sms_notification_count` for DNS GTM instances and the accepting account and region for VPC peering connections.
- Filter KMS keys and secrets by dedicated KMS instance and secrets by type. Return ECS invocation output for queries by ID.
- Expose response rules in ALB queries, additional CEN, GPDB and NAS attributes, and dual-stack NAS mount target domains.

BUG FIXES:

- Accept `dbfs.large` and `PostgreSQL` without trailing spaces in DBFS instance configurations.
- Ignore unsupported `enable_backup_log` settings on Redis Community Edition instances and report the actual backup log state.
- Disable sticky sessions by default for ALB instance and IP server groups when the sticky session block is omitted.
- Retry MongoDB password resets during instance state transitions and wait for SSL changes to complete.
- Honor the configured `fc` endpoint for Function Compute API calls. Treat an empty `vpc_config` as unset and validate incomplete configurations.
- Reuse the existing CloudMonitor Enterprise instance when activation reports that the service is already enabled.
- Preserve empty ECS tag values, refresh instance RAM roles on import and tolerate missing network interfaces during reads.
- Prevent recurring diffs for ALB redirects and independently attached bandwidth packages, EventBridge rule parameters, NLB address versions and ECS command working directories.
- Fix ALB response header conditions and retry transient conflicts when deleting ALB rules and Express Connect Router VPC associations.
- Avoid unnecessary replacements for HBase instances without an explicit VPC and RocketMQ instances with service-managed auto scaling.
- Fix KVStore import drift, distinguish the requested PolarDB minor version from the version returned by the service and fill missing PolarDB connection details from cluster endpoints.
- Handle missing CMS event patterns and workspace names containing colons in event notification policy IDs.
- Correct CEN route table association filtering and handle error responses returned with HTTP 2xx for Express Connect Router route map associations.
- Preserve enabled HBR backup locks, retry transient OSS bucket policy read failures after writes and send the execution frequency when updating scheduled aggregate Config rules.
- Skip empty network ACL entry descriptions and update VPC route propagation only when the live setting differs.

## 2.6.0 (December 11, 2026)

FEATURES:

- **New Resource:** `alicloud_apig_consumer_group`
- **New Resource:** `alicloud_apig_policy_attachment`
- **New Resource:** `alicloud_cloud_firewall_asset`
- **New Resource:** `alicloud_cloud_firewall_explicit_proxy_config`
- **New Resource:** `alicloud_cms_contact_group`
- **New Resource:** `alicloud_ecs_plan_maintenance_window`
- **New Resource:** `alicloud_emr_serverless_spark_workspace`
- **New Resource:** `alicloud_polardb_search`
- **New Resource:** `alicloud_rds_db_instance_security_group_rule`
- **New Resource:** `alicloud_rds_postgres_extensions`
- **New Resource:** `alicloud_redis_tair_ai_gateway_instance`
- **New Data Source:** `alicloud_apig_consumer_groups`
- **New Data Source:** `alicloud_apig_policy_attachments`
- **New Data Source:** `alicloud_bailian_models`
- **New Data Source:** `alicloud_bailian_workspaces`
- **New Data Source:** `alicloud_cloud_firewall_explicit_proxy_configs`
- **New Data Source:** `alicloud_cms_contact_groups`
- **New Data Source:** `alicloud_ecs_plan_maintenance_windows`
- **New Data Source:** `alicloud_emr_serverless_spark_workspaces`
- **New Data Source:** `alicloud_polardb_search`
- **New Data Source:** `alicloud_rds_db_instance_security_group_rules`
- **New Data Source:** `alicloud_rds_postgres_extensions`
- **New Data Source:** `alicloud_realtime_compute_policies`
- **New Data Source:** `alicloud_redis_tair_ai_gateway_instances`
- **New List Resource:** `alicloud_cs_kubernetes_addon`
- **New List Resource:** `alicloud_ecs_key_pair`

ENHANCEMENTS:

- Support the sa-east-1, eu-west-2 and eu-west-3 regions in provider region validation.
- Honor configured endpoints for OTS OpenAPI and data requests.
- Renew Container Registry Enterprise Edition subscriptions in place.
- Allow clearing the password from AMQP static account state and accept UDP in Cloud Firewall control policy queries.

BUG FIXES:

- Shorten the initial wait and remove the two-retry cap for transient errors during Redis Tair instance creation. Retry KVStore instance operations on socket timeouts.
- Retry RocketMQ whitelist update conflicts and Resource Manager resource group deletion conflicts.
- Wait for the vSwitch to become available when binding or unbinding a route table.
- Clear stale CMS metric rule targets and serialize multi-parameter Config rules in aggregate compliance packs correctly.
- Preserve the default update policy on PolarDB cluster import and skip Elasticsearch admin password updates when no password source is configured.
- Handle malformed modules.json entries during provider module address lookup.

## 2.5.0 (December 4, 2026)

FEATURES:

- **New Resource:** `alicloud_bss_open_api_report_definition`
- **New Resource:** `alicloud_cms_contact`
- **New Resource:** `alicloud_dlf_next_catalog`
- **New Resource:** `alicloud_esa_error_pages_redirect_rule`
- **New Resource:** `alicloud_express_connect_router_route_map_association`
- **New Resource:** `alicloud_ram_account_access_key_policy`
- **New Resource:** `alicloud_realtime_compute_vvp_namespace`
- **New Resource:** `alicloud_resource_manager_resource_share_accepter`
- **New Resource:** `alicloud_sae_load_balancer_nlb`
- **New Resource:** `alicloud_vpc_prefix_list_entry`
- **New Data Source:** `alicloud_bss_open_api_report_definitions`
- **New Data Source:** `alicloud_cms_contacts`
- **New Data Source:** `alicloud_dlf_next_catalogs`
- **New Data Source:** `alicloud_express_connect_router_route_map_associations`
- **New Data Source:** `alicloud_max_compute_quotas`
- **New Data Source:** `alicloud_ram_account_access_key_policy`
- **New Data Source:** `alicloud_realtime_compute_vvp_namespaces`
- **New Data Source:** `alicloud_ros_template_estimate_cost`
- **New Data Source:** `alicloud_sae_load_balancer_nlb`
- **New Data Source:** `alicloud_star_rocks_instances`

ENHANCEMENTS:

- CMS group metric rules support in-place updates to `interval`.
- Clarify CMS contact group types and configuration and lifecycle behavior for ActionTrail, SLS, OSS and RAM resources.
- docs: correct alicloud_eflo_cluster and alicloud_eflo_node_group `system_disk` and `file_system_mount_enabled` version annotations to v2.4.0.
- API Gateway supports existing SLS projects and route deployment.
- ECP instances expose private and public IP addresses. GA ACL names and entry descriptions accept Chinese characters.
- HBase instances expose IP whitelists and accept more than 200 core instances. RDS instances support multiple IP whitelist groups, and parameter groups support MySQL 8.4.
- FC v3 functions support additional GPU card types and larger GPU memory settings.
- Message Service subscriptions support DirectMail attributes. OTS tables support stream expiration.
- SLB listeners support additional attributes. NAT IPs support IPv4 prefixes and prefix counts.
- VPN customer gateways and enhanced VPN gateways support resource group IDs.
- Resource Manager shared targets allow changing wait_for_association in place.
- Align CMS v2 alert rule resource and data source fields.

BUG FIXES:

- Suppress equivalent JSON policy diffs for SLS log projects.
- Recognize server errors in wrapped SDK messages when classifying retries.
- Handle transient ESA delivery task creation errors, throttled cache reserve reads and global compression rule updates.
- Treat missing ECS security group rules as successfully deleted.
- Complete creation of triggered OOS executions and force deletion of waiting executions.
- Retry SLS OSS export creation when the project is temporarily unavailable and explain unsupported Logtail imports.

## 2.4.0 (November 27, 2026)

FEATURES:

- **New Data Source documentation:** `alicloud_ecs_auto_provisioning_groups`
- **New Data Source documentation:** `alicloud_ecs_image_pipeline_executions`
- **New Data Source:** `alicloud_polardb_network_channels`
- **New Data Source documentation:** `alicloud_reserved_instances`
- **New Data Source documentation:** `alicloud_rocketmq_consumer_groups`
- **New Data Source documentation:** `alicloud_rocketmq_instances`
- **New Data Source documentation:** `alicloud_rocketmq_topics`
- **New Resource documentation:** `alicloud_pvtz_inbound_endpoint`

ENHANCEMENTS:

- Provider: extend V4 request signing support for legacy ECS, NAS, CMS, SLS, OTS, MNS, FC and VPC calls.
- resource/alicloud_eflo_node_group: support `system_disk.file_system_mount_enabled`.
- resource/alicloud_sae_application: support `oidc_role_name`. ([#11615](https://github.com/aliyun/terraform-provider-alicloud/pull/11615))

BUG FIXES:

- resource/alicloud_cs_kubernetes_addon: run the addon uninstall operation on delete. ([#11617](https://github.com/aliyun/terraform-provider-alicloud/pull/11617))
- resource/alicloud_eflo_cluster: preserve the resource group ID when the service returns an empty value.
- resource/alicloud_express_connect_router_tr_association: only delete attachments owned by the association.
- resource/alicloud_slb_master_slave_server_group: retry transient errors when creating a master-slave server group.

## 2.3.0 (November 19, 2026)

NOTES:

- resource/alicloud_rocketmq_instance: destroying a Subscription instance now requests an immediate refund and waits for release. Terraform retains the instance in state if it cannot confirm the refund. Review prepaid instances in destroy plans before applying.
- resource/alicloud_security_group_rule: `cidr_ip` accepts a single IPv4 address or CIDR. Split configurations containing multiple CIDRs into one rule per CIDR.
- resource/alicloud_slb_domain_extension: use `listener_port` for new configurations. The existing `frontend_port` argument is deprecated. Specify exactly one of the two.
- resource/alicloud_realtime_compute_vvp_instance: the provider now uses the October 2021 API. The `zone_id` argument is deprecated. ([#11598](https://github.com/aliyun/terraform-provider-alicloud/pull/11598))

FEATURES:

- **New Resource:** `alicloud_cs_auto_repair_policy` ([#11593](https://github.com/aliyun/terraform-provider-alicloud/pull/11593))
- **New Resource:** `alicloud_slb_listener_acl_attachment`
- **New Data Source:** `alicloud_cs_auto_repair_policies` ([#11593](https://github.com/aliyun/terraform-provider-alicloud/pull/11593))
- **New Data Source:** `alicloud_esa_site_environments` ([#11592](https://github.com/aliyun/terraform-provider-alicloud/pull/11592))
- **New Data Source:** `alicloud_threat_detection_sca_details` ([#11443](https://github.com/aliyun/terraform-provider-alicloud/pull/11443))

ENHANCEMENTS:

- resource/alicloud_cs_kubernetes_node_pool: bind an auto repair policy with `auto_repair_policy_id` and configure concurrent repair and unhealthy node thresholds. The legacy `restart_node` setting is deprecated. ([#11593](https://github.com/aliyun/terraform-provider-alicloud/pull/11593))
- resource/alicloud_cs_managed_kubernetes and data-source/alicloud_cs_kubernetes_version: configure and query the Kubernetes version support policy. ([#11509](https://github.com/aliyun/terraform-provider-alicloud/pull/11509))
- data-source/alicloud_cs_clusters: expose cluster `connections` when `enable_details` is enabled.
- data-source/alicloud_cs_kubernetes_addons: fetch installed add-ons in batches and apply ID and name filters earlier. ([#11599](https://github.com/aliyun/terraform-provider-alicloud/pull/11599))
- resource/alicloud_disk, resource/alicloud_ecs_disk and their data sources: support Regional ESSD disks (`cloud_regional_disk_auto`). ([#11583](https://github.com/aliyun/terraform-provider-alicloud/pull/11583))
- resource/alicloud_ecd_desktop: support `subnet_id`. Data-source/alicloud_ecd_desktops now returns disk details. ([#11600](https://github.com/aliyun/terraform-provider-alicloud/pull/11600), [#11602](https://github.com/aliyun/terraform-provider-alicloud/pull/11602))
- resource/alicloud_eci_container_group: support `acr_registry_info.arn_service` and `arn_user` for pulling images across accounts. ([#11601](https://github.com/aliyun/terraform-provider-alicloud/pull/11601))
- resource/alicloud_express_connect_router_express_connect_router: expose `disabled_route_entries` and `granted_instances`.
- resource/alicloud_express_connect_router_vpc_association: manage the association description and allowed-prefix mode. The VPC associations data source also returns the description.
- resource/alicloud_ots_table: support auto-increment primary keys and local transactions. Resource/alicloud_ots_tunnel now supports `start_offset`, `end_offset` and `start_offset_flag` for Stream tunnels.
- resource/alicloud_polardb_cluster: upgrade `hot_standby_cluster` from `OFF` to `ON` in place on eligible PolarDB for MySQL clusters. Other transitions still require replacement.
- resource/alicloud_polardb_endpoint: support `scc_mode`. Resource/alicloud_polardb_parameter_group now supports `resource_group_id`.
- resource/alicloud_rocketmq_instance: accept international commodity codes.
- data-source/alicloud_slb_listeners: expose each listener's ID in the format accepted by `alicloud_slb_listener` import.
- resource/alicloud_ssl_certificates_service_certificate and resource/alicloud_cas_certificate: expose `cert_identifier`.
- resource/alicloud_threat_detection_instance: support `ai_digital`, `image_scan` and `cspm_instance`. ([#11596](https://github.com/aliyun/terraform-provider-alicloud/pull/11596))
- resource/alicloud_vpn_pbr_route_entry: support `description` and `priority`.

BUG FIXES:

- resource/alicloud_cr_ee_instance: prevent an empty instance list on the international site from causing Terraform to plan a replacement.
- resource/alicloud_db_instance: skip invalid `auto_renew_period` and `optimized_writes` values when refreshing state.
- resource/alicloud_ecs_launch_template and resource/alicloud_launch_template: preserve system disk encryption during updates.
- resource/alicloud_ots_search_index: correctly restore the instance name, table name, index name and TTL on import. ([#11586](https://github.com/aliyun/terraform-provider-alicloud/pull/11586))
- resource/alicloud_polardb_cluster and resource/alicloud_polardb_zonal_db_cluster: return non-retryable update errors to Terraform, including errors from zonal cluster storage updates. ([#11590](https://github.com/aliyun/terraform-provider-alicloud/pull/11590), [#11591](https://github.com/aliyun/terraform-provider-alicloud/pull/11591))
- resource/alicloud_ram_user_policy_attachment, resource/alicloud_ram_role_policy_attachment and resource/alicloud_ram_group_policy_attachment: match policy names case-insensitively. ([#11595](https://github.com/aliyun/terraform-provider-alicloud/pull/11595))
- resource/alicloud_sls_collection_policy: detect removal of `resource_directory`.
- resource/alicloud_tag_created_by and resource/alicloud_governance_service_activation: use the Terraform Plugin Framework's built-in timeout handling. ([#11587](https://github.com/aliyun/terraform-provider-alicloud/pull/11587))
- resource/alicloud_vpc_ipv6_gateway: match the service's length and URL-prefix restrictions for the gateway name and description.
- provider: build with Go 1.26.10, which includes a security fix for `crypto/x509`.

## 2.2.0 (November 6, 2026)

NOTES:

- resource/alicloud_dts_subscription_job and resource/alicloud_dts_synchronization_job: require the canonical `DtsJobId` for imports and job identity checks. If existing state contains a DTS instance ID, back up the state, verify the intended job, and re-import its `DtsJobId` as described in the resource documentation. ([#10412](https://github.com/aliyun/terraform-provider-alicloud/issues/10412))
- resource/alicloud_esa_image_transform: `enable` is now required. Set it explicitly to `on` or `off` when upgrading. ([#11176](https://github.com/aliyun/terraform-provider-alicloud/issues/11176))
- resource/alicloud_cloud_firewall_vpc_cen_tr_firewall: changes to `tr_attachment_master_zone` or `tr_attachment_slave_zone` now force resource replacement. ([#11295](https://github.com/aliyun/terraform-provider-alicloud/issues/11295))
- resource/alicloud_threat_detection_service_linked_role: default `service_linked_role` to `AliyunServiceRoleForSas` and refuse to adopt an existing role automatically. State created without an explicit role name on v1.283.0-v2.1.0 may require re-import; follow the migration instructions in the resource documentation before applying. ([#11455](https://github.com/aliyun/terraform-provider-alicloud/issues/11455))

FEATURES:

- **New Resource:** `alicloud_dts_check_job` ([#10244](https://github.com/aliyun/terraform-provider-alicloud/issues/10244))
- **New Resource:** `alicloud_direct_mail_dedicated_ip_pool` ([#10601](https://github.com/aliyun/terraform-provider-alicloud/issues/10601))
- **New Resource:** `alicloud_direct_mail_config_set` ([#10601](https://github.com/aliyun/terraform-provider-alicloud/issues/10601))
- **New Resource:** `alicloud_arms_notification_policy` ([#10694](https://github.com/aliyun/terraform-provider-alicloud/issues/10694))
- **New Resource:** `alicloud_arms_webhook_contact` ([#10694](https://github.com/aliyun/terraform-provider-alicloud/issues/10694))
- **New Resource:** `alicloud_tag_created_by` ([#11143](https://github.com/aliyun/terraform-provider-alicloud/issues/11143))
- **New Resource:** `alicloud_governance_service_activation` ([#11157](https://github.com/aliyun/terraform-provider-alicloud/issues/11157))
- **New Resource:** `alicloud_esa_site_environment` ([#11179](https://github.com/aliyun/terraform-provider-alicloud/issues/11179))
- **New Resource:** `alicloud_dts_gad_instance` ([#11378](https://github.com/aliyun/terraform-provider-alicloud/issues/11378))
- **New Data Source:** `alicloud_cms_metric_list` ([#10150](https://github.com/aliyun/terraform-provider-alicloud/issues/10150))
- **New Data Source:** `alicloud_direct_mail_dedicated_ip_pools` ([#10601](https://github.com/aliyun/terraform-provider-alicloud/issues/10601))
- **New Data Source:** `alicloud_direct_mail_config_sets` ([#10601](https://github.com/aliyun/terraform-provider-alicloud/issues/10601))
- **New Data Source:** `alicloud_rds_db_instance_performance` ([#10802](https://github.com/aliyun/terraform-provider-alicloud/issues/10802))
- **New Data Source:** `alicloud_oos_inventories` ([#11429](https://github.com/aliyun/terraform-provider-alicloud/issues/11429))
- **New Data Source:** `alicloud_rds_databases` ([#11453](https://github.com/aliyun/terraform-provider-alicloud/issues/11453))

ENHANCEMENTS:

- resource/alicloud_vod_domain: support `env` for SSL certificate deployment. ([#10196](https://github.com/aliyun/terraform-provider-alicloud/issues/10196))
- resource/alicloud_redis_tair_instance: support `replica_count` and `slave_replica_count`. ([#10799](https://github.com/aliyun/terraform-provider-alicloud/issues/10799))
- resource/alicloud_dts_migration_job: support `data_check_configure`. ([#10244](https://github.com/aliyun/terraform-provider-alicloud/issues/10244))
- resource/alicloud_polardb_cluster: support TDE automatic key rotation for PostgreSQL-compatible and Oracle syntax-compatible clusters. ([#10385](https://github.com/aliyun/terraform-provider-alicloud/issues/10385))
- resource/alicloud_kvstore_instance and resource/alicloud_redis_tair_instance: support Elastic Burst and per-shard additional bandwidth. ([#10584](https://github.com/aliyun/terraform-provider-alicloud/issues/10584), [#11372](https://github.com/aliyun/terraform-provider-alicloud/issues/11372))
- resource/alicloud_cms_addon_release: support `entity_rules` and deprecate `dry_run`. ([#10835](https://github.com/aliyun/terraform-provider-alicloud/issues/10835))
- resource/alicloud_vod_domain: support `ssl_protocol`, `cert_id`, `cert_name`, `cert_type`, `cert_region`, `ssl_pub` and `ssl_pri`. ([#11054](https://github.com/aliyun/terraform-provider-alicloud/issues/11054))
- resource/alicloud_nas_file_system: support `auto_upgrade_config` for CPFS SE file systems; data-source/alicloud_nas_file_systems: export `auto_upgrade_config`. ([#11085](https://github.com/aliyun/terraform-provider-alicloud/issues/11085))
- resource/alicloud_ecs_disk and resource/alicloud_disk: support `force_delete` to convert and release PrePaid data disks on destroy. ([#11108](https://github.com/aliyun/terraform-provider-alicloud/issues/11108))
- resource/alicloud_rds_backup: export the create-time `backup_job_id`. ([#11109](https://github.com/aliyun/terraform-provider-alicloud/issues/11109))
- resource/alicloud_pvtz_zone_record: support AAAA (IPv6) records. ([#11138](https://github.com/aliyun/terraform-provider-alicloud/issues/11138))
- resource/alicloud_polardb_backup_policy: support advanced backup policies and custom advanced data backup rules. Switching from `Normal` to `Advanced` is irreversible. ([#11149](https://github.com/aliyun/terraform-provider-alicloud/issues/11149))
- resource/alicloud_esa_image_transform: support `auto_avif` and `auto_webp`, and export `config_type`. ([#11176](https://github.com/aliyun/terraform-provider-alicloud/issues/11176))
- resource/alicloud_db_instance: support `force_encryption` for PostgreSQL. ([#11223](https://github.com/aliyun/terraform-provider-alicloud/issues/11223))
- resource/alicloud_dts_synchronization_instance: support updating `auto_pay` for existing subscription instances. ([#11224](https://github.com/aliyun/terraform-provider-alicloud/issues/11224))
- resource/alicloud_privatelink_vpc_endpoint_connection: support `traffic_control_mode` and export `endpoint_owner_id`; data-source/alicloud_privatelink_vpc_endpoint_connections: export both attributes. ([#11277](https://github.com/aliyun/terraform-provider-alicloud/issues/11277))
- resource/alicloud_cloud_firewall_vpc_cen_tr_firewall: support `firewall_vpc_id`, `firewall_vswitch_id`, and the `manual` and `semi-managed` route modes; make `firewall_vpc_cidr` optional and deprecate `firewall_subnet_cidr`, `tr_attachment_master_cidr` and `tr_attachment_slave_cidr`. ([#11295](https://github.com/aliyun/terraform-provider-alicloud/issues/11295))
- resource/alicloud_ecd_desktop: support `desktop_timers`; resource/alicloud_ecd_policy_group: support `internet_communication_protocol`, `recording_duration`, `client_types`, `end_user_apply_admin_coordinate` and `end_user_group_coordinate`. ([#11345](https://github.com/aliyun/terraform-provider-alicloud/issues/11345))
- resource/alicloud_realtime_compute_vvp_instance: support `default_namespace_resource_spec`. ([#11392](https://github.com/aliyun/terraform-provider-alicloud/issues/11392))
- resource/alicloud_kvstore_instance and resource/alicloud_redis_tair_instance: support write-only `password_wo` and `password_wo_version`. ([#11409](https://github.com/aliyun/terraform-provider-alicloud/issues/11409))
- resource/alicloud_mongodb_instance and resource/alicloud_mongodb_sharding_instance: support write-only `account_password_wo` and `account_password_wo_version`. ([#11410](https://github.com/aliyun/terraform-provider-alicloud/issues/11410))
- resource/alicloud_db_database: support `account_name`, `account_privilege` and `collation_name`. ([#11411](https://github.com/aliyun/terraform-provider-alicloud/issues/11411))
- resource/alicloud_elasticsearch_instance: support write-only `password_wo` and `password_wo_version`. ([#11412](https://github.com/aliyun/terraform-provider-alicloud/issues/11412))
- resource/alicloud_elasticsearch_instance: support `search_node_configuration` and `index_node_configuration`. ([#11428](https://github.com/aliyun/terraform-provider-alicloud/issues/11428))
- resource/alicloud_instance: support the `cloud_essd_xc0` and `cloud_essd_xc1` disk categories. ([#11436](https://github.com/aliyun/terraform-provider-alicloud/issues/11436))
- docs: use `maxmemory-policy` in the alicloud_kvstore_instance example configurations. ([#11438](https://github.com/aliyun/terraform-provider-alicloud/issues/11438))
- docs: correct the ID format and import example for alicloud_cen_transit_router_route_table_propagation. ([#11464](https://github.com/aliyun/terraform-provider-alicloud/issues/11464))
- resource/alicloud_wafv3_domain: support `redirect.backend_ports`. ([#11466](https://github.com/aliyun/terraform-provider-alicloud/issues/11466))

BUG FIXES:

- resource/alicloud_alb_acl, resource/alicloud_alb_acl_entry_attachment and resource/alicloud_alb_listener_acl_attachment: retry `AclStatusNotStable` errors. ([#10157](https://github.com/aliyun/terraform-provider-alicloud/issues/10157))
- resource/alicloud_ess_scaling_configuration: preserve out-of-band `user_data` and tags, reconcile tag removal, and reject negative IPv6 address counts during planning. ([#10343](https://github.com/aliyun/terraform-provider-alicloud/issues/10343))
- resource/alicloud_dts_subscription_job and resource/alicloud_dts_synchronization_job: use the canonical job ID when updating job names and reject mismatched job identities. ([#10412](https://github.com/aliyun/terraform-provider-alicloud/issues/10412))
- resource/alicloud_cs_kubernetes and data-source/alicloud_cs_cluster_credential: return kubeconfig parsing errors instead of panicking, and propagate state-setting errors. ([#10596](https://github.com/aliyun/terraform-provider-alicloud/issues/10596))
- resource/alicloud_apig_plugin: fix read errors when using the AI gateway. ([#11081](https://github.com/aliyun/terraform-provider-alicloud/issues/11081))
- resource/alicloud_nas_file_system: wait for asynchronously persisted `description` and `resource_group_id` values after creation. ([#11085](https://github.com/aliyun/terraform-provider-alicloud/issues/11085))
- resource/alicloud_privatelink_vpc_endpoint_service: include `zone_id` in the resource set hash. ([#11104](https://github.com/aliyun/terraform-provider-alicloud/issues/11104))
- resource/alicloud_redis_tair_instance: retry `SocketTimeout.Exception` errors. ([#11105](https://github.com/aliyun/terraform-provider-alicloud/issues/11105))
- resource/alicloud_ess_eci_scaling_configuration: fix empty-string defaults in environment variable attributes. ([#11107](https://github.com/aliyun/terraform-provider-alicloud/issues/11107))
- resource/alicloud_rds_backup: correctly parse the composite resource ID when deleting a backup. ([#11109](https://github.com/aliyun/terraform-provider-alicloud/issues/11109))
- resource/alicloud_rocketmq_instance: send `trace_on` only when explicitly configured. ([#11110](https://github.com/aliyun/terraform-provider-alicloud/issues/11110))
- resource/alicloud_tag_created_by: propagate the lifecycle context through retries. ([#11157](https://github.com/aliyun/terraform-provider-alicloud/issues/11157))
- resource/alicloud_alikafka_topic: avoid perpetual `configs` diffs caused by server-managed keys and JSON value representation. ([#11158](https://github.com/aliyun/terraform-provider-alicloud/issues/11158))
- provider: restore SLS endpoint cache reuse across API calls. ([#11208](https://github.com/aliyun/terraform-provider-alicloud/issues/11208))
- resource/alicloud_oos_service_setting: correctly detect OSS delivery changes, send the complete delivery configuration on update, and avoid a read panic. ([#11210](https://github.com/aliyun/terraform-provider-alicloud/issues/11210))
- resource/alicloud_esa_certificate: fix invalid certificate type errors during creation. ([#11215](https://github.com/aliyun/terraform-provider-alicloud/issues/11215))
- resource/alicloud_nlb_server_group: accept `TCP_UDP` while preserving `TCPSSL` in schema validation for compatibility. ([#11222](https://github.com/aliyun/terraform-provider-alicloud/issues/11222), [#11502](https://github.com/aliyun/terraform-provider-alicloud/issues/11502))
- resource/alicloud_ecd_policy_group: prevent read drift for policy attributes and configured `client_types`. ([#11345](https://github.com/aliyun/terraform-provider-alicloud/issues/11345))
- resource/alicloud_polardb_cluster: make `encrypt_new_tables` Optional and Computed to prevent plan drift. ([#11426](https://github.com/aliyun/terraform-provider-alicloud/issues/11426))
- provider: honor `NO_PROXY` for tea-roa clients and preserve endpoint ports when bypassing a proxy. ([#11437](https://github.com/aliyun/terraform-provider-alicloud/issues/11437))
- resource/alicloud_threat_detection_service_linked_role: reconcile role status with Security Center and prevent unintended adoption of existing roles. ([#11455](https://github.com/aliyun/terraform-provider-alicloud/issues/11455))
- provider: restore skip-aware validation for DTS, IMS and PAI Workspace resources. ([#11459](https://github.com/aliyun/terraform-provider-alicloud/issues/11459))
- provider: preserve configured client timeouts when rebuilding the SLS SDK configuration. ([#11461](https://github.com/aliyun/terraform-provider-alicloud/issues/11461))
- provider: honor configured client timeouts in Function Compute and OSS v2 clients. ([#11463](https://github.com/aliyun/terraform-provider-alicloud/issues/11463))
- resource/alicloud_vpc: make `system_route_table_description` and `system_route_table_name` Optional and Computed to prevent persistent diffs when omitted. ([#11468](https://github.com/aliyun/terraform-provider-alicloud/issues/11468))
- resource/alicloud_dts_gad_instance: use the configured provider client through ResourceBase metadata. ([#11476](https://github.com/aliyun/terraform-provider-alicloud/issues/11476))
- provider: derive legacy SDK timeouts from provider settings and preserve defaults when timeout settings are omitted. ([#11477](https://github.com/aliyun/terraform-provider-alicloud/issues/11477))
- provider: refresh `credentials_uri` credentials before expiration. ([#11479](https://github.com/aliyun/terraform-provider-alicloud/issues/11479))
- data-source/alicloud_cs_kubernetes_addons: preserve error context; resource/alicloud_polardb_endpoint: prevent endpoint-specific retry rules from affecting other operations. ([#11483](https://github.com/aliyun/terraform-provider-alicloud/issues/11483))
- resource/alicloud_amqp_instance: release PayAsYouGo and Serverless instances on destroy. ([#11095](https://github.com/aliyun/terraform-provider-alicloud/issues/11095))
- resource/alicloud_amqp_instance: serialize CreateInstance tags as a JSON string. ([#11500](https://github.com/aliyun/terraform-provider-alicloud/issues/11500))
- resource/alicloud_cs_kubernetes, resource/alicloud_cs_managed_kubernetes, resource/alicloud_cs_edge_kubernetes and resource/alicloud_cs_serverless_kubernetes: tolerate denied optional kubeconfig reads during cluster refresh and clear stale credential state when access is denied. ([#11498](https://github.com/aliyun/terraform-provider-alicloud/issues/11498), [#11503](https://github.com/aliyun/terraform-provider-alicloud/issues/11503))
- resource/alicloud_esa_waf_rule: preserve sibling rules when updating phases that require batch updates. ([#11579](https://github.com/aliyun/terraform-provider-alicloud/issues/11579))
- provider: refresh file-based OIDC role credentials before expiration and honor `session_expiration`. ([#11580](https://github.com/aliyun/terraform-provider-alicloud/issues/11580))
- resource/alicloud_ecd_desktop: send `host_name` correctly on creation, read the actual host name, and suppress changes to this create-only attribute. ([#11581](https://github.com/aliyun/terraform-provider-alicloud/issues/11581))

## 2.1.0 (October 22, 2026)

FEATURES:

- **New Resource:** `alicloud_polardb_gateway_model_service` ([#10582](https://github.com/aliyun/terraform-provider-alicloud/issues/10582))
- **New Resource:** `alicloud_polardb_gateway_model_api` ([#10582](https://github.com/aliyun/terraform-provider-alicloud/issues/10582))
- **New Resource:** `alicloud_polardb_gateway_consumer_group` ([#10585](https://github.com/aliyun/terraform-provider-alicloud/issues/10585))
- **New Resource:** `alicloud_polardb_gateway_consumer` ([#10585](https://github.com/aliyun/terraform-provider-alicloud/issues/10585))
- **New Resource:** `alicloud_polardb_gateway_budget_policy` ([#10586](https://github.com/aliyun/terraform-provider-alicloud/issues/10586))
- **New Resource:** `alicloud_polardb_gateway_rate_limit_policy` ([#10586](https://github.com/aliyun/terraform-provider-alicloud/issues/10586))
- **New Resource:** `alicloud_polardb_gateway_cost_rule` ([#10592](https://github.com/aliyun/terraform-provider-alicloud/issues/10592))
- **New Resource:** `alicloud_polardb_polar_fs` ([#10623](https://github.com/aliyun/terraform-provider-alicloud/issues/10623))
- **New Resource:** `alicloud_polardb_polar_fs_endpoint` ([#10623](https://github.com/aliyun/terraform-provider-alicloud/issues/10623))
- **New Resource:** `alicloud_ecs_snapshot_lock` ([#10773](https://github.com/aliyun/terraform-provider-alicloud/issues/10773))
- **New Resource:** `alicloud_oss_access_point_policy` ([#11076](https://github.com/aliyun/terraform-provider-alicloud/issues/11076))
- **New Data Source:** `alicloud_polardb_gateway_model_services` ([#10582](https://github.com/aliyun/terraform-provider-alicloud/issues/10582))
- **New Data Source:** `alicloud_polardb_gateway_model_apis` ([#10582](https://github.com/aliyun/terraform-provider-alicloud/issues/10582))
- **New Data Source:** `alicloud_polardb_gateway_consumer_groups` ([#10585](https://github.com/aliyun/terraform-provider-alicloud/issues/10585))
- **New Data Source:** `alicloud_polardb_gateway_consumers` ([#10585](https://github.com/aliyun/terraform-provider-alicloud/issues/10585))
- **New Data Source:** `alicloud_polardb_gateway_budget_policies` ([#10586](https://github.com/aliyun/terraform-provider-alicloud/issues/10586))
- **New Data Source:** `alicloud_polardb_gateway_rate_limit_policies` ([#10586](https://github.com/aliyun/terraform-provider-alicloud/issues/10586))
- **New Data Source:** `alicloud_polardb_gateway_cost_rules` ([#10592](https://github.com/aliyun/terraform-provider-alicloud/issues/10592))
- **New Data Source:** `alicloud_polardb_polar_fs_instances` ([#10623](https://github.com/aliyun/terraform-provider-alicloud/issues/10623))
- **New Data Source:** `alicloud_polardb_lakebase_tenant_token` ([#10623](https://github.com/aliyun/terraform-provider-alicloud/issues/10623))
- **New Data Source:** `alicloud_sae_application_groups` ([#10929](https://github.com/aliyun/terraform-provider-alicloud/issues/10929))
- **New Data Source:** `alicloud_sae_application_instances` ([#11039](https://github.com/aliyun/terraform-provider-alicloud/issues/11039))
- **New Ephemeral Resource:** `alicloud_sts_token` — fetches temporary access credentials through AssumeRole without persisting them to state or plan. Requires Terraform 1.10 or later. Served by the framework provider. ([#10788](https://github.com/aliyun/terraform-provider-alicloud/issues/10788))
- **New Ephemeral Resource:** `alicloud_ram_access_key` — creates a temporary RAM access key for use during Terraform operations and deletes it when the ephemeral resource closes. Requires Terraform 1.10 or later. Served by the framework provider. ([#11047](https://github.com/aliyun/terraform-provider-alicloud/issues/11047))

ENHANCEMENTS:

- resource/alicloud_mse_gateway: support resource_group_id and tags. ([#10358](https://github.com/aliyun/terraform-provider-alicloud/issues/10358))
- resource/alicloud_dts_subscription_job: support source_endpoint_ssl and fail fast when prechecks fail. ([#10490](https://github.com/aliyun/terraform-provider-alicloud/issues/10490))
- resource/alicloud_pai_workspace_experiment: support labels. ([#10698](https://github.com/aliyun/terraform-provider-alicloud/issues/10698))
- resource/alicloud_message_service_topic: support enable_sse, sse_type, sse_algorithm and kms_key_id. ([#10706](https://github.com/aliyun/terraform-provider-alicloud/issues/10706))
- resource/alicloud_kvstore_instance and resource/alicloud_redis_tair_instance: export the CA certificate when SSL is enabled. ([#10757](https://github.com/aliyun/terraform-provider-alicloud/issues/10757))
- resource/alicloud_gpdb_instance: support effective_time and sql_collector_status. ([#10763](https://github.com/aliyun/terraform-provider-alicloud/issues/10763))
- docs: update the README for the 2.x provider line. ([#10796](https://github.com/aliyun/terraform-provider-alicloud/issues/10796))
- resource/alicloud_kvstore_instance: support global_security_group_list. ([#10798](https://github.com/aliyun/terraform-provider-alicloud/issues/10798))
- resource/alicloud_elasticsearch_instance: support in-place resource_group_id updates. ([#10805](https://github.com/aliyun/terraform-provider-alicloud/issues/10805))
- docs: align alicloud_ecs_capacity_reservation end_time semantics with the API and document platform as ForceNew. ([#10807](https://github.com/aliyun/terraform-provider-alicloud/issues/10807))
- resource/alicloud_instance: support managed_host_id and configurable additional_attributes. ([#10816](https://github.com/aliyun/terraform-provider-alicloud/issues/10816))
- resource/alicloud_cms_integration_policy: support entity_group.entity_user_id, entity_group.cluster_namespace and entity_group.disable_policy_share. ([#10823](https://github.com/aliyun/terraform-provider-alicloud/issues/10823))
- resource/alicloud_dts_migration_instance and resource/alicloud_dts_migration_job: support MariaDB source and destination engines with case-insensitive validation. ([#10825](https://github.com/aliyun/terraform-provider-alicloud/issues/10825))
- resource/alicloud_privatelink_vpc_endpoint: allow endpoint_type Reverse. ([#10826](https://github.com/aliyun/terraform-provider-alicloud/issues/10826))
- resource/alicloud_pai_service: support service_uid. ([#10827](https://github.com/aliyun/terraform-provider-alicloud/issues/10827))
- resource/alicloud_rds_clone_db_instance: apply tags atomically during CloneDBInstance creation. ([#10828](https://github.com/aliyun/terraform-provider-alicloud/issues/10828))
- docs: document the HTTPS coordinating node prerequisite for alicloud_elasticsearch_instance. ([#10832](https://github.com/aliyun/terraform-provider-alicloud/issues/10832))
- data-source/alicloud_oss_bucket_objects: export x_oss_hash_crc64ecma. ([#10859](https://github.com/aliyun/terraform-provider-alicloud/issues/10859))
- docs: fix NOTE callout placement so attribute guidance is attached to the relevant field. ([#11030](https://github.com/aliyun/terraform-provider-alicloud/issues/11030))
- resource/alicloud_slb_acl_entry_attachment: support batch ACL entries. ([#11055](https://github.com/aliyun/terraform-provider-alicloud/issues/11055))
- docs: add an alicloud_privatelink_vpc_endpoint example using vpc_endpoint_zone. ([#11063](https://github.com/aliyun/terraform-provider-alicloud/issues/11063))
- docs: document the requirement to configure at least one delivery target for alicloud_actiontrail_trail. ([#11075](https://github.com/aliyun/terraform-provider-alicloud/issues/11075))
- docs: pin the region in the alicloud_privatelink_vpc_endpoint endpoint zone example to match the endpoint service. ([#11093](https://github.com/aliyun/terraform-provider-alicloud/issues/11093))

BUG FIXES:

- resource/alicloud_dts_synchronization_job: reconcile instance_class against the actual job class; resource/alicloud_dts_synchronization_instance: accept the full class set and document instance_class as create-only. ([#10173](https://github.com/aliyun/terraform-provider-alicloud/issues/10173))
- data-source/alicloud_polardb_node_classes: normalize db_type and db_version engine matching. ([#10280](https://github.com/aliyun/terraform-provider-alicloud/issues/10280))
- resource/alicloud_ecs_disk: confirm category conversion before enabling bursting. ([#10303](https://github.com/aliyun/terraform-provider-alicloud/issues/10303))
- resource/alicloud_oss_access_point: clear stale vpc_configuration for non-VPC access points to avoid unnecessary replacement. ([#10484](https://github.com/aliyun/terraform-provider-alicloud/issues/10484))
- resource/alicloud_elasticsearch_instance: prevent a provider crash when parsing Kibana private network responses. ([#10600](https://github.com/aliyun/terraform-provider-alicloud/issues/10600))
- data-source/alicloud_express_connect_router_express_connect_routers: add the missing tags element schema. ([#10711](https://github.com/aliyun/terraform-provider-alicloud/issues/10711))
- data-source/alicloud_arms_environments: add the missing tags element schema and refine read handling. ([#10725](https://github.com/aliyun/terraform-provider-alicloud/issues/10725))
- resource/alicloud_click_house_db_cluster: avoid a panic when cold storage State is missing. ([#10729](https://github.com/aliyun/terraform-provider-alicloud/issues/10729))
- resource/alicloud_ots_instance: add the missing tags element schema. ([#10753](https://github.com/aliyun/terraform-provider-alicloud/issues/10753))
- resource/alicloud_message_service_queue: add the missing tags element schema. ([#10764](https://github.com/aliyun/terraform-provider-alicloud/issues/10764))
- resource/alicloud_nlb_server_group: suppress order-only health_check_http_code diffs. ([#10785](https://github.com/aliyun/terraform-provider-alicloud/issues/10785))
- provider: resolve credential profiles separately for each provider instance to prevent profile leakage between aliases. ([#10800](https://github.com/aliyun/terraform-provider-alicloud/issues/10800))
- provider: report credential profile read and parse errors during configuration instead of silently ignoring them; validate profile field types to prevent panics. ([#10801](https://github.com/aliyun/terraform-provider-alicloud/issues/10801))
- resource/alicloud_dts_migration_job: wait for start and suspend operations to reach their target states during updates, and report precheck or migration failures. ([#10825](https://github.com/aliyun/terraform-provider-alicloud/issues/10825))
- resource/alicloud_db_instance and resource/alicloud_ddoscoo_instance: return an error when destroying PrePaid instances instead of silently removing them from Terraform state. ([#10833](https://github.com/aliyun/terraform-provider-alicloud/issues/10833))
- resource/alicloud_adb_db_cluster_lake_version, resource/alicloud_cloud_storage_gateway_gateway, resource/alicloud_ecp_instance, resource/alicloud_ecs_dedicated_host, resource/alicloud_ga_bandwidth_package, resource/alicloud_ga_basic_accelerator, resource/alicloud_hologram_instance, resource/alicloud_mongodb_serverless_instance, resource/alicloud_mongodb_sharding_instance, resource/alicloud_nat_gateway, resource/alicloud_ocean_base_instance, resource/alicloud_realtime_compute_vvp_instance, resource/alicloud_rds_ddr_instance, resource/alicloud_reserved_instance, resource/alicloud_simple_application_server_instance, resource/alicloud_vpn_gateway and resource/alicloud_yundun_dbaudit_instance: return an error when destroying PrePaid instances instead of silently removing them from Terraform state. ([#10834](https://github.com/aliyun/terraform-provider-alicloud/issues/10834))
- resource/alicloud_security_group_rule: return readable errors for malformed import IDs instead of panicking. ([#10837](https://github.com/aliyun/terraform-provider-alicloud/issues/10837))
- resource/alicloud_vpn_gateway_vpn_attachment: preserve explicit tunnel updates and unknown values; resource/alicloud_kvstore_instance: handle missing EngineVersion values. ([#10857](https://github.com/aliyun/terraform-provider-alicloud/issues/10857))
- provider: return errors for invalid API value conversions instead of panicking. ([#10884](https://github.com/aliyun/terraform-provider-alicloud/issues/10884))
- resource/alicloud_redis_global_security_ip_group: fix read errors. ([#10907](https://github.com/aliyun/terraform-provider-alicloud/issues/10907))
- resource/alicloud_router_interface: preserve deletion errors; resource/alicloud_express_connect_router_interface: wait for deletion; resource/alicloud_vpc: retry router interface dependency errors. ([#11037](https://github.com/aliyun/terraform-provider-alicloud/issues/11037))
- resource/alicloud_cloud_firewall_instance_v2: release subscription instances on destroy and reject unsupported billing changes during planning. ([#11060](https://github.com/aliyun/terraform-provider-alicloud/issues/11060))
- resource/alicloud_cdn_domain_config: retry FlowControlError responses. ([#11070](https://github.com/aliyun/terraform-provider-alicloud/issues/11070))
- resource/alicloud_cs_kubernetes and Kubernetes cluster data sources: tolerate nodes with missing IP addresses instead of panicking. ([#11087](https://github.com/aliyun/terraform-provider-alicloud/issues/11087))
- provider: add the regional eflo_controller endpoint fallback. ([#11094](https://github.com/aliyun/terraform-provider-alicloud/issues/11094))

## 2.0.0 (October 12, 2026)

This is the first stable release of the 2.x line. It rolls up every change merged from the 1.x line since v2.0.0-beta5 — no additional 1.x section has been cut since `1.294.0` (`1.295.0` remains unreleased) — plus the v2-only changes below. Changes that merged to the 1.x line after the v2.0.0-beta5 cut are also listed below; with the 1.x line no longer maintained after this release, they will never appear in a released 1.x section.

FEATURES:

- **New Ephemeral Resource:** `alicloud_cr_ee_authorization_token` — fetches a temporary Container Registry Enterprise Edition login credential through the `GetAuthorizationToken` API without persisting it to the state or plan, for use in provider configuration, locals, provisioners, and other ephemeral resources. Requires Terraform 1.10 or later. Served by the framework provider. ([#10776](https://github.com/aliyun/terraform-provider-alicloud/issues/10776))
- **New Resource:** `alicloud_cloud_firewall_fw_switch`. ([#10748](https://github.com/aliyun/terraform-provider-alicloud/issues/10748))

ENHANCEMENTS:

- resource/alicloud_nas_file_system: support Agentic storage type for standard file systems; skip general-purpose NAS recycle bin/ACL calls on Agentic file systems. ([#10774](https://github.com/aliyun/terraform-provider-alicloud/issues/10774))
- resource/alicloud_ebs_disk_replica_group: support enable_rtc and updatable rpo; data-source/alicloud_ebs_disk_replica_groups: export enable_rtc. ([#10775](https://github.com/aliyun/terraform-provider-alicloud/issues/10775))
- docs: add MySQL 8.4 version to RDS documentation. ([#10722](https://github.com/aliyun/terraform-provider-alicloud/issues/10722))

BUG FIXES:

- resource/alicloud_nlb_server_group: preserve health_check_http_code order in read. ([#10762](https://github.com/aliyun/terraform-provider-alicloud/issues/10762))

## 2.0.0-beta5 (October 10, 2026)

This beta rolls up every change merged from the 1.x line since v2.0.0-beta4 — see the `1.291.0`, `1.292.0`, `1.293.0` and `1.294.0` sections of [CHANGELOG.md](CHANGELOG.md) — plus the v2-only changes below. Changes that merged to the 1.x line after the `1.294.0` changelog cut are also listed below, ahead of their appearance in any released 1.x section.

FEATURES:

- **New Ephemeral Resource:** `alicloud_kms_secret` — reads a KMS secret's value through the `GetSecretValue` API without persisting it to the state or plan, for use in provider configuration, write-only attributes, and other ephemeral resources. Requires Terraform 1.10 or later. Served by the framework provider. ([#10650](https://github.com/aliyun/terraform-provider-alicloud/issues/10650))
- **New Ephemeral Resource:** `alicloud_oos_secret_parameter` — reads an OOS secret parameter's decrypted value through the `GetSecretParameter` API without persisting it to the state or plan, for use in provider configuration, write-only attributes, and other ephemeral resources. Requires Terraform 1.10 or later. Served by the framework provider. ([#10662](https://github.com/aliyun/terraform-provider-alicloud/issues/10662))
- **New Ephemeral Resource:** `alicloud_kms_plaintext` — decrypts a KMS ciphertext through the `Decrypt` API without persisting the plaintext to the state or plan, for use in provider configuration, write-only attributes, and other ephemeral resources. Requires Terraform 1.10 or later. Served by the framework provider. ([#10677](https://github.com/aliyun/terraform-provider-alicloud/issues/10677))
- **New Ephemeral Resource:** `alicloud_cs_cluster_credential` — fetches an ACK cluster kubeconfig through the `DescribeClusterUserKubeconfig` API without persisting the credential to the state or plan, for use in provider configuration, locals, provisioners, and other ephemeral resources. Requires Terraform 1.10 or later. Served by the framework provider. ([#10747](https://github.com/aliyun/terraform-provider-alicloud/issues/10747))
- **New Action:** `alicloud_ssl_certificates_service_pca_cert_sync` — synchronizes a batch of existing PCA (private CA) client certificates to the SSL Certificates service in one shot, the same operation as "Batch Synchronize to SSL Certificates" in the PCA console. Requires Terraform 1.14 or later. Served by the framework provider. ([#10567](https://github.com/aliyun/terraform-provider-alicloud/issues/10567))
- **New Resource:** `alicloud_ims_user` — the IMS user resource, served by the framework provider. ([#10515](https://github.com/aliyun/terraform-provider-alicloud/issues/10515))

ENHANCEMENTS:

- resource/alicloud_oos_parameter: support the write-only attribute `value_wo` with `value_wo_version` as its change trigger, so the parameter value can be managed without being persisted in the state or plan. ([#10505](https://github.com/aliyun/terraform-provider-alicloud/issues/10505))
- resource/alicloud_kms_ciphertext: support the write-only attribute `plaintext_wo` with `plaintext_wo_version` as its change trigger, so the plaintext can be managed without being persisted in the state or plan. ([#10598](https://github.com/aliyun/terraform-provider-alicloud/issues/10598))
- resource/alicloud_ssl_certificates_service_certificate: support the write-only attribute `key_wo` with `key_wo_version` as its change trigger, so the certificate private key can be managed without being persisted in the state or plan. ([#10602](https://github.com/aliyun/terraform-provider-alicloud/issues/10602))
- resource/alicloud_rds_account: support the write-only attribute `account_password_wo` with `account_password_wo_version` as its change trigger, so the account password can be managed without being persisted in the state or plan. ([#10615](https://github.com/aliyun/terraform-provider-alicloud/issues/10615))
- resource/alicloud_gpdb_account: support the write-only attribute `account_password_wo` with `account_password_wo_version` as its change trigger, so the account password can be managed without being persisted in the state or plan. ([#10619](https://github.com/aliyun/terraform-provider-alicloud/issues/10619))
- resource/alicloud_polardb_account: support the write-only attribute `account_password_wo` with `account_password_wo_version` as its change trigger, so the account password can be managed without being persisted in the state or plan. ([#10636](https://github.com/aliyun/terraform-provider-alicloud/issues/10636))
- resource/alicloud_kvstore_account: support the write-only attribute `account_password_wo` with `account_password_wo_version` as its change trigger, so the account password can be managed without being persisted in the state or plan. ([#10637](https://github.com/aliyun/terraform-provider-alicloud/issues/10637))
- resource/alicloud_nlb_server_group: support ip_version_affinity_mode; data-source/alicloud_nlb_server_groups: support ip_version_affinity_mode. ([#10708](https://github.com/aliyun/terraform-provider-alicloud/issues/10708))
- data-source/alicloud_cloud_control_prices: add desire_attributes_json to support nested pricing attributes. ([#10742](https://github.com/aliyun/terraform-provider-alicloud/issues/10742))
- resource/alicloud_apig_policy: retry on transient 409 Conflict.DomainIsProcessing. ([#10736](https://github.com/aliyun/terraform-provider-alicloud/issues/10736))
- provider: support HTTP proxy for TableStore clients.
- resource/alicloud_image_import: migrate nvme_support from the disk_device_mapping block to the features block, updating it in place via ModifyImageAttribute instead of forcing a re-import. ([#10607](https://github.com/aliyun/terraform-provider-alicloud/issues/10607))
- docs: clarify auto_repair requires node-lifecycle-controller and ack-node-problem-detector addons for alicloud_cs_kubernetes_node_pool. ([#10741](https://github.com/aliyun/terraform-provider-alicloud/issues/10741))

BUG FIXES:

- resource/alicloud_oss_bucket_website: fix create failing with ResourceNotfound due to delayed config visibility. ([#10734](https://github.com/aliyun/terraform-provider-alicloud/issues/10734))
- resource/alicloud_nas_file_system: suppress vpc_id/vswitch_id replace diff; resource/alicloud_nas_mount_target: mark vswitch_id Computed. ([#10461](https://github.com/aliyun/terraform-provider-alicloud/issues/10461))
- resource/alicloud_vpn_gateway_vpn_attachment: detect nested tunnel updates while preserving set semantics. ([#10523](https://github.com/aliyun/terraform-provider-alicloud/issues/10523))
- resource/alicloud_cloud_firewall_address_book: prevent address list ordering drift. ([#10750](https://github.com/aliyun/terraform-provider-alicloud/issues/10750))
- resource/alicloud_threat_detection_check_config: prevent selected checks ordering drift. ([#10745](https://github.com/aliyun/terraform-provider-alicloud/issues/10745))
- resource/alicloud_gpdb_instance, resource/alicloud_click_house_db_cluster and resource/alicloud_mse_cluster: return an error when destroying PrePaid instances instead of silently removing them from Terraform state. ([#10740](https://github.com/aliyun/terraform-provider-alicloud/issues/10740))
- resource/alicloud_slb_load_balancer, resource/alicloud_eip_address and resource/alicloud_alikafka_instance: return an error when destroying PrePaid instances instead of silently removing them from Terraform state. ([#10746](https://github.com/aliyun/terraform-provider-alicloud/issues/10746))
- provider: the `1.294.0` kubeconfig error propagation and nil guards for resource/alicloud_cs_kubernetes, resource/alicloud_cs_managed_kubernetes and resource/alicloud_cs_serverless_kubernetes were reverted on the 1.x line and are not part of this beta. ([#10755](https://github.com/aliyun/terraform-provider-alicloud/issues/10755))

## 2.0.0-beta4 (August 27, 2026)

This beta rolls up every change merged from the 1.x line since v2.0.0-beta3 — see the `1.290.0` section of [CHANGELOG.md](CHANGELOG.md) — plus the v2-only changes below.

BREAKING CHANGES:

- resource/alicloud_amqp_exchange: `create_time` changed from `TypeInt` to `TypeString`, fixing a provider panic on 32-bit builds. No configuration or state migration is needed; expressions that consumed it as a number now need `tonumber`. ([#10254](https://github.com/aliyun/terraform-provider-alicloud/issues/10254))
- resource/alicloud_amqp_instance: `create_time` changed from `TypeInt` to `TypeString`, fixing a provider panic on 32-bit builds. No configuration or state migration is needed; expressions that consumed it as a number now need `tonumber`. ([#10254](https://github.com/aliyun/terraform-provider-alicloud/issues/10254))
- resource/alicloud_amqp_static_account: `create_time` changed from `TypeInt` to `TypeString`, fixing a provider panic on 32-bit builds. No configuration or state migration is needed; expressions that consumed it as a number now need `tonumber`. ([#10254](https://github.com/aliyun/terraform-provider-alicloud/issues/10254))

ENHANCEMENTS:

- provider: move ProtoV5ProviderServerFactory from package framework into the provider subpackage, resolving a cyclic import between the `alicloud` root and `framework` packages. ([#10269](https://github.com/aliyun/terraform-provider-alicloud/issues/10269))
- provider: migrate `helper/resource` retry helpers to the `helper/retry` subpackage, removing the last SDK v1 retry dependency from the provider. ([#10255](https://github.com/aliyun/terraform-provider-alicloud/issues/10255), [#10266](https://github.com/aliyun/terraform-provider-alicloud/issues/10266))

## 2.0.0-beta3 (August 19, 2026)

This beta rolls up every change merged from the 1.x line since v2.0.0-beta2 — see the `1.288.0` and `1.289.0` sections of [CHANGELOG.md](CHANGELOG.md) — plus the v2-only changes below.

FEATURES:

- **Terraform Plugin Framework:** the provider binary now serves a `terraform-plugin-framework` provider alongside the existing `terraform-plugin-sdk/v2` one, muxed behind `tf5muxserver`. Protocol version, provider address and provider schema are unchanged; new resources and data sources can be authored framework-native, and the framework-only concept types (ephemeral resources, provider functions, list resources, actions) become available for the first time.
- **New Data Source:** `alicloud_ims_default_domain` — the default domain of the Alibaba Cloud account, backed by the Ims `GetDefaultDomain` API. Served by the framework provider.
- **New Function:** `arn_build` — builds an Alibaba Cloud Resource Name (ARN) of the form `acs:<service>:<region>:<account_id>:<resource>` from its constituent parts, invoked as `provider::alicloud::arn_build(service, region, account_id, resource)`. Mirrors the AWS provider's `arn_build` function. Requires Terraform 1.8+ with the provider declared in `required_providers`.
- **New Function:** `arn_parse` — parses an Alibaba Cloud Resource Name (ARN) of the form `acs:<service>:<region>:<account_id>:<resource>` into an object with `service`, `region`, `account_id` and `resource` attributes, invoked as `provider::alicloud::arn_parse(arn)`. The attributes are the arguments of `arn_build`, so the two compose. Any colons beyond the fourth belong to the resource and are kept as part of it. Unlike `arn_build`, which formats whatever it is given, `arn_parse` reports an error for a string that is not an ARN. Mirrors the AWS provider's `arn_parse` function. Requires Terraform 1.8+ with the provider declared in `required_providers`.

ENHANCEMENTS:

- deps: bump `golang.org/x/crypto` to 0.52.0 and `google.golang.org/grpc` to 1.82.1.

BUG FIXES:

- provider: close the partial-state window before the success return in resource/alicloud_reserved_instance and resource/alicloud_cs_kubernetes_node_pool. SDK v2 deleted the `d.SetPartial` whitelist that `d.Partial(true)` filtered against, inverting the flag's meaning from "persist only these keys" to "persist nothing", so a window still open at a successful return wrote prior state instead of what `d.Set` staged: an `alicloud_reserved_instance` attribute update was discarded, and an `alicloud_cs_kubernetes_node_pool` scale-down reported success while leaving the old `node_count` in state and re-planning the same diff. Eleven `Partial` calls that cannot affect any outcome have also been removed. ([#10210](https://github.com/aliyun/terraform-provider-alicloud/issues/10210))

## 2.0.0-beta2 (August 4, 2026)

This beta rolls up every change merged from the 1.x line since v2.0.0-beta1 — see the `1.287.0` section of [CHANGELOG.md](CHANGELOG.md) — plus the v2-only fix below.

BUG FIXES:

- provider: report the actual provider version in the API `User-Agent`. `.goreleaser.yml` injected `-X main.version`, but `main.go` declares no `version` variable, so the linker discarded the value silently and v2.0.0-beta1 identified itself to Alibaba Cloud as `Terraform-Provider/1.286.0`. The ldflag now targets `alicloud/connectivity.providerVersion`, the variable that actually feeds the User-Agent, and the baked-in constant tracks the v2 line so unstamped local builds no longer claim v1. The stale `-X main.commit` flag has been dropped. ([#10109](https://github.com/aliyun/terraform-provider-alicloud/issues/10109))

## 2.0.0-beta1 (July 27, 2026)

FEATURES:

- **Terraform Plugin SDK v2:** the whole provider (all resources, data sources and the acceptance-test harness) has been migrated from `terraform-plugin-sdk` v1 to `terraform-plugin-sdk/v2`.

BREAKING CHANGES:

- provider: migrate from `terraform-plugin-sdk` v1 to `terraform-plugin-sdk/v2`. Terraform CLI 0.11 and earlier are no longer supported. Before upgrading, move to v1.282.0 or later and confirm `terraform plan` is clean. See the [Version 2 Upgrade Guide](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/version-2-upgrade).
- provider: `d.SetPartial` is not supported by `terraform-plugin-sdk/v2`, so all 1437 call sites across 210 resources have been removed. Partial-state tracking on a failed apply is therefore no longer in effect.
- resource/alicloud_cr_repo, data-source/alicloud_cr_repos: the backing Container Registry API (version `2016-06-07`) is no longer available, so both are non-functional and must be removed from your configuration. `domain_list` also changed from `TypeMap` to `TypeList`.
- resource/alicloud_api_gateway_instance: `to_connect_vpc_ip_block` changed from `TypeMap` to `TypeList`. Existing state is upgraded automatically by a v0 -> v1 state upgrader; configurations must be updated from map syntax to block syntax.
- resource/alicloud_cs_edge_kubernetes, resource/alicloud_cs_kubernetes: `runtime`, `certificate_authority` and `connections` changed from `TypeMap` to `TypeList`. Existing state is upgraded automatically; update attribute references from map-key syntax to list-index syntax.
- resource/alicloud_cs_managed_kubernetes: `certificate_authority` and `connections` changed from `TypeMap` to `TypeList`. Existing state is upgraded automatically.
- resource/alicloud_cs_edge_kubernetes: cluster creation now goes through the ROA Container Service `CreateCluster` API instead of the legacy `CreateManagedKubernetesCluster`, and exactly one default Edge node pool must be configured.
- data-source/alicloud_instance_types: `instance_types.gpu`, `instance_types.burstable_instance` and `instance_types.local_storage` changed from `TypeMap` to `TypeList`.
- data-source/alicloud_db_instance_classes: `instance_classes.storage_range` changed from `TypeMap` to `TypeList`.
- data-source/alicloud_cs_cluster_credential: `certificate_authority` changed from `TypeMap` to `TypeList`.
- data-source/alicloud_cs_edge_kubernetes_clusters, data-source/alicloud_cs_kubernetes_clusters, data-source/alicloud_cs_managed_kubernetes_clusters, data-source/alicloud_cs_serverless_kubernetes_clusters: `clusters.connections` changed from `TypeMap` to `TypeList`.
- provider: `terraform-plugin-sdk/v2` dropped support for the `Removed:` schema property, so the 157 placeholder schema entries across 39 resources and data sources that existed only to emit "this field has been removed in vX" errors have been deleted. These arguments already had no effect in 1.x; configurations that still reference them now fail with Terraform's generic "Unsupported argument" error instead of the provider's explanatory message. Affected resources include `alicloud_instance`, `alicloud_nat_gateway`, `alicloud_cms_alarm`, `alicloud_slb_listener`, `alicloud_lindorm_instance`, `alicloud_sae_application`, `alicloud_ros_stack_group`, `alicloud_eci_container_group` and the `alicloud_cs_*` family.

DEPRECATIONS:

- provider: sync deprecation notices from the documentation into the schema. 72 resources and data sources that were already documented as deprecated (including `alicloud_mns_*`, `alicloud_network_acl_entries`, `alicloud_network_acl_attachment`, `alicloud_slb_attachment`, `alicloud_router_interface*`, `alicloud_scdn_*`, `alicloud_waf_domain`, `alicloud_waf_instance`, `alicloud_tsdb_instance`, `alicloud_kvstore_backup_policy`, `alicloud_rdc_organization`, `alicloud_config_delivery_channel`, `alicloud_emr_cluster`) now emit a deprecation warning at plan time.
- resource/alicloud_dbfs_*, data-source/alicloud_dbfs_*: mark all DBFS resources and data sources as deprecated since v1.279.0.
- data-source/alicloud_bp_studio_applications: deprecate `applications.topo_url`; it is no longer returned by the server.

ENHANCEMENTS:

- docs: add the Version 2 upgrade guide (`guides/version-2-upgrade`) documenting every type change and state migration in this release.
- provider: add v0 -> v1 state upgraders for `alicloud_api_gateway_instance`, `alicloud_cr_repo`, `alicloud_cs_edge_kubernetes`, `alicloud_cs_kubernetes` and `alicloud_cs_managed_kubernetes` so existing state is migrated in place.
- provider: migrate the acceptance-test plumbing from `Providers` to `ProviderFactories`.
- resource/alicloud_cs_edge_kubernetes: add the computed `slb_id` attribute and a dedicated delete path.
- resource/alicloud_cen_transit_router: mark `support_multicast` as Computed.
- resource/alicloud_polardb_database: mark `account_name` as Computed.
- resource/alicloud_emrv2_cluster: apply the auto scaling policy via `PutAutoScalingPolicy` after `CreateNodeGroup`.
- resource/alicloud_ebs_solution_instance: switch tag creation to the `TagResources` API.
- resource/alicloud_gpdb_instance: wait for `seg_node_num` to converge after an update.
- resource/alicloud_dms_enterprise_workspace: send `WorkspaceRegion` on create.
- resource/alicloud_ram_login_profile: only send `Password` when it actually changed.
- resource/alicloud_selectdb_db_instance: simplify how the upgrade target version is resolved.
- resource/alicloud_ecd_command: retry on error code `CloudAssistant.NotReady`.
- resource/alicloud_ecd_desktop: retry on error code `INTERNAL_ERROR`.
- resource/alicloud_ecd_network_package: add `Updating` to the pending states when waiting.
- resource/alicloud_polardb_cluster: retry `DescribeParameters` on throttling, and retry on `OperationDenied.DBClusterStatus`.
- resource/alicloud_dms_airflow: retry on `DMS.AIRFLOW.InternalError`.
- resource/alicloud_resource_manager_policy_attachment: add create and delete timeouts, and retry on `EntityNotExist.Role`.
- resource/alicloud_ots_tunnel: treat `OTSPermissionDenied` as temporarily unavailable and retry.
- provider: `NotFoundError` now recognizes OTS tunnel errors — `ParamInvalid` with "tunnel not exist", and `PermissionDenied` with "is not found" or "instance is not running" — as not-found.
- resource/alicloud_dms_enterprise_user: treat the `DELETE` state as not-found.
- resource/alicloud_ens_instance: raise the create, update and delete timeouts to 60 minutes.
- resource/alicloud_ens_eip_instance_attachment: raise the create and delete timeouts to 10 minutes.
- resource/alicloud_edas_k8s_cluster: raise the delete timeout to 60 minutes and treat `ClusterImportStatus` 4 as already deleted.
- resource/alicloud_data_works_project: wait for `PaiTaskEnabled` to converge, align throttling retries and degrade gracefully when the waiter cannot resolve.
- resource/alicloud_simple_application_server_custom_image: wait for the asynchronous create and delete to complete.
- resource/alicloud_vpc_ipam_service: treat `ExceedPurchaseLimit` as already-opened so opening the service is idempotent.
- resource/alicloud_compute_nest_service_instance: suppress the spurious `operation_metadata.resources` ForceNew diff.
- resource/alicloud_oss_access_point: sync status before the next operation.
- build: add `terraform-registry-manifest.json` declaring Terraform plugin protocol version 5.0.
- deps: bump Go module dependencies and vendor `hc-install` v0.9.5.

BUG FIXES:

- provider: guard the SDK v2 unknown-value sentinel in the credential configuration. ([#10038](https://github.com/aliyun/terraform-provider-alicloud/issues/10038))
- provider: remove `d.Set` calls targeting attributes absent from the schema, which panic under SDK v2. Affects resource/alicloud_cassandra_cluster, resource/alicloud_cassandra_data_center, resource/alicloud_mse_nacos_config, resource/alicloud_polardb_cluster, resource/alicloud_slb_domain_extension, resource/alicloud_cloud_firewall_vpc_firewall, resource/alicloud_cloud_firewall_vpc_firewall_cen (`id`); resource/alicloud_cs_edge_kubernetes and resource/alicloud_cs_kubernetes (various); resource/alicloud_vpc_route_entry (`name`); resource/alicloud_vpc_public_ip_address_pool (`zones`); resource/alicloud_security_center_service_linked_role (`product_name`); resource/alicloud_db_readonly_instance (`ssl_status`); resource/alicloud_yundun_dbaudit_instance (`region_id`); resource/alicloud_bastionhost_instance (`ad_auth_server.has_password`); data-source/alicloud_cs_kubernetes_node_pools (`names`). These attributes were never declared, so they were never present in state.
- resource/alicloud_nas_smb_acl_attachment: fix a panic caused by a boolean-to-string conversion.
- resource/alicloud_governance_account: format `account_id` as an int in Read to fix a panic.
- resource/alicloud_rds_db_proxy: fix an `ssl_status` panic.
- resource/alicloud_image: cast `disk_device_mapping.size` to an int in Read.
- resource/alicloud_image_import: read back through its own Read function instead of `alicloud_image`'s.
- resource/alicloud_ros_stack: marshal `stack_policy_body` to a JSON string in Read.
- resource/alicloud_express_connect_router_interface: cast `has_reservation_data` to a string in Read.
- resource/alicloud_instance: cast `deployment_set_group_no` to a string in Read.
- resource/alicloud_adb_backup_policy: cast `backup_retention_period` to a string in Read.
- resource/alicloud_gpdb_external_data_service: parse `service_id` as an integer in Read.
- resource/alicloud_gpdb_hadoop_data_source, resource/alicloud_gpdb_remote_adb_data_source: stop setting the integer id attributes from string ID parts.
- resource/alicloud_amqp_instance: only send `security_group_id` and `vpc_id` when they are set, and parse `create_time` from RFC3339 into the integer attribute.
- resource/alicloud_ecs_instance_set: read `tags` from the nested `Tags.Tag` structure.
- resource/alicloud_mse_engine_namespace: declare five missing Computed schema fields.
- resource/alicloud_config_rule: convert `resource_types_scope` to a comma-separated string for the deprecated `scope_compliance_resource_types`, and drop a redundant type assertion on a `TypeList` `d.Get`.
- resource/alicloud_click_house_db_cluster, resource/alicloud_click_house_account: fix the `resource_group_id` update wait and the account-type perpetual diff.
- resource/alicloud_polardb_account_privilege: sort `db_names` to avoid plan drift.
- resource/alicloud_sls_logtail_config: fix the persistent diff on `input_detail` and `output_detail`.
- resource/alicloud_sls_logtail_pipeline_config: fix the non-empty plan caused by API auto-populated fields.
- resource/alicloud_kms_instance: remove the invalid `instance_id` set.
- resource/alicloud_max_compute_quota, data-source/alicloud_maxcompute_service: repair the service data source and pay-as-you-go quota re-creation.
- resource/alicloud_rds_upgrade_db_instance, resource/alicloud_rds_clone_db_instance: fix the `ssl_enabled` typo.
- resource/alicloud_dts_migration_job: stop translating `payment_type` to and from `PayType`.
- resource/alicloud_ram_role_attachment: propagate create errors instead of swallowing them, and refresh state after create.
- resource/alicloud_yundun_dbaudit_instance: use `ALIYUN::DBAUDIT::INSTANCE` as the tag resource type, and drop the obsolete hardcoded `SeriesCode`/`NetworkType`/`RegionId` spec parameters.
- resource/alicloud_ens_instance_security_group_attachment: read `security_group_id` from the resource ID instead of the describe response.
- resource/alicloud_ens_security_group: treat `InvalidSecurityGroupId.NotFound` as not-found in Read.
- resource/alicloud_esa_routine: fix `NotFound` handling.
- resource/alicloud_fcv3_function: fix clearing `gpu_config` on update.
- resource/alicloud_pai_workspace_datasetversion: treat error code `201300002` as `NotFound`.
- resource/alicloud_pai_service, resource/alicloud_pai_workspace_dataset: fix SDK v2 read regressions.
- resource/alicloud_auto_provisioning_group: fix the resource and the `EcsSccSupportedRegions` region list.
- resource/alicloud_simple_application_server_firewall_rule: handle the asynchronous delete.
- data-source/alicloud_bastionhost_instances: report `storage` and `bandwidth` per instance instead of at the top level.
- data-source/alicloud_adb_db_cluster_lake_versions: cast `expired` to a string.
- data-source/alicloud_emrv2_clusters: return an empty result when `ListClusters` reports `ResourceNotFound`.
- data-source/alicloud_simple_application_server_snapshots: make the `status` filter case-insensitive.
- data-source/alicloud_simple_application_server_disks: make the `disk_type` filter case-insensitive.
- provider: resolve `go vet` warnings and lint issues across the package.

This file tracks the v2.x of the provider. Changes to the v1.x stay in [CHANGELOG.md](CHANGELOG.md).

For migration instructions, see the [Version 2 Upgrade Guide](https://registry.terraform.io/providers/aliyun/alicloud/latest/docs/guides/version-2-upgrade).
