## 1.296.0 (Unreleased)

## 1.295.0 (December 8, 2026)

- **New Resource:** `alicloud_cloud_firewall_fw_switch` manages Internet firewall protection for public IP assets. ([#10748](https://github.com/aliyun/terraform-provider-alicloud/pull/10748))

ENHANCEMENTS:

- resource/alicloud_ebs_disk_replica_group: support `enable_rtc` and updating `rpo`. The `alicloud_ebs_disk_replica_groups` data source also exposes `enable_rtc`. ([#10775](https://github.com/aliyun/terraform-provider-alicloud/pull/10775))
- resource/alicloud_mse_gateway: support `resource_group_id` and `tags`. ([#10358](https://github.com/aliyun/terraform-provider-alicloud/pull/10358))
- resource/alicloud_nas_file_system: support Agentic storage and skip unsupported recycle bin and ACL operations. ([#10774](https://github.com/aliyun/terraform-provider-alicloud/pull/10774))

BUG FIXES:

- resource/alicloud_elasticsearch_instance: fix a crash when reading Kibana private network responses. ([#10600](https://github.com/aliyun/terraform-provider-alicloud/pull/10600))
- resource/alicloud_nlb_server_group: prevent persistent diffs when the API reorders `health_check_http_code`. ([#10785](https://github.com/aliyun/terraform-provider-alicloud/pull/10785))
- resource/alicloud_threat_detection_service_linked_role: require explicit import of existing roles and report deletion failure reasons. Configurations that omitted `service_linked_role` on v1.283.0 through v1.294.0 may require re-import after upgrading. ([#11633](https://github.com/aliyun/terraform-provider-alicloud/pull/11633))
- data-source/alicloud_arms_environments: define the tags element type. ([#10725](https://github.com/aliyun/terraform-provider-alicloud/pull/10725))
- data-source/alicloud_express_connect_router_express_connect_routers: define the tags element type. ([#10711](https://github.com/aliyun/terraform-provider-alicloud/pull/10711))
- resource/alicloud_message_service_queue: define the tags element type. ([#10764](https://github.com/aliyun/terraform-provider-alicloud/pull/10764))
- resource/alicloud_ots_instance: define the tags element type. ([#10753](https://github.com/aliyun/terraform-provider-alicloud/pull/10753))

## 1.294.0 (October 8, 2026)

- **New Resource:** `alicloud_realtime_compute_variable` ([#10556](https://github.com/aliyun/terraform-provider-alicloud/issues/10556))
- **New Resource:** `alicloud_kvcachestore_kv_cache_store` ([#10578](https://github.com/aliyun/terraform-provider-alicloud/issues/10578))
- **New Data Source:** `alicloud_kvcachestore_kv_cache_stores` ([#10578](https://github.com/aliyun/terraform-provider-alicloud/issues/10578))
- **New Data Source:** `alicloud_ess_eci_scaling_configurations` ([#10604](https://github.com/aliyun/terraform-provider-alicloud/issues/10604))
- **New Data Source:** `alicloud_apig_secrets` ([#10639](https://github.com/aliyun/terraform-provider-alicloud/issues/10639))
- **New Data Source:** `alicloud_realtime_compute_variables` ([#10669](https://github.com/aliyun/terraform-provider-alicloud/issues/10669))

ENHANCEMENTS:

- resource/alicloud_ess_alb_server_group_attachment: retry ScalingActivityInProgress errors. ([#10316](https://github.com/aliyun/terraform-provider-alicloud/issues/10316))
- resource/alicloud_ga_accelerator: support Anycast ip_set_config and bandwidth; data-source/alicloud_ga_accelerators: expose ip_set_config and bandwidth; data-source/alicloud_ga_endpoint_groups: expose IpTarget vpc_id, vswitch_ids, enable_proxy_protocol and sub_address. ([#10345](https://github.com/aliyun/terraform-provider-alicloud/issues/10345))
- resource/alicloud_milvus_instance: support auto_renew, is_multi_az_storage, load_replicas, promotion_no, expire_time, order_id, running_time, components.pay_type, components.data_disk and security_group_ids; mark components.disk_size_type as ForceNew. ([#10347](https://github.com/aliyun/terraform-provider-alicloud/issues/10347))
- resource/alicloud_ecd_desktop_group: support pay_type and make end_user_ids optional; resource/alicloud_ecd_desktop_group and data-source/alicloud_ecd_desktop_groups: remove misleading sensitive flags. ([#10562](https://github.com/aliyun/terraform-provider-alicloud/issues/10562))
- docs: correct alicloud_milvus_instance attribute version annotations to v1.294.0. ([#10605](https://github.com/aliyun/terraform-provider-alicloud/issues/10605))
- data-source/alicloud_polardb_endpoints: retry DescribeDBClusterEndpoints on transient connection resets. ([#10609](https://github.com/aliyun/terraform-provider-alicloud/issues/10609))
- resource/alicloud_polardb_cluster_endpoint: support scc_mode. ([#10617](https://github.com/aliyun/terraform-provider-alicloud/issues/10617))
- resource/alicloud_pai_workspace_workspace: add actionable hints for create-time name conflicts. ([#10658](https://github.com/aliyun/terraform-provider-alicloud/issues/10658))
- docs: add Network Proxy guidance and clean up provider configuration documentation. ([#10660](https://github.com/aliyun/terraform-provider-alicloud/issues/10660))
- resource/alicloud_esa_certificate: support digicert_single and digicert_wildcard certificate types. ([#10661](https://github.com/aliyun/terraform-provider-alicloud/issues/10661))
- docs: clarify console display semantics for alicloud_network_acl name and description fields. ([#10663](https://github.com/aliyun/terraform-provider-alicloud/issues/10663))
- resource/alicloud_instance: support cpu_options accelerators for vQAT. ([#10668](https://github.com/aliyun/terraform-provider-alicloud/issues/10668))

BUG FIXES:

- resource/alicloud_vpc_dhcp_options_set_attachment: use the configured delete timeout for state refresh. ([#10510](https://github.com/aliyun/terraform-provider-alicloud/issues/10510))
- resource/alicloud_ecd_desktop_group: fix perpetual diffs from reordered end_user_ids and prevent replacement for API-returned directory_id. ([#10562](https://github.com/aliyun/terraform-provider-alicloud/issues/10562))
- provider: enable SDK auto-retry and evict idle connections to prevent resets on pooled sessions. ([#10635](https://github.com/aliyun/terraform-provider-alicloud/issues/10635))
- resource/alicloud_cs_kubernetes, resource/alicloud_cs_managed_kubernetes and resource/alicloud_cs_serverless_kubernetes: return kubeconfig errors and guard nil responses to prevent panics. ([#10652](https://github.com/aliyun/terraform-provider-alicloud/issues/10652))
- data-source/alicloud_cdn_service: remove the silent ModifyCdnService call from the read path. ([#10666](https://github.com/aliyun/terraform-provider-alicloud/issues/10666))
- resource/alicloud_vpc_dhcp_options_set_attachment: tolerate OperationFailed.AttachmentNotExist during deletion. ([#10671](https://github.com/aliyun/terraform-provider-alicloud/issues/10671))
- resource/alicloud_kvstore_instance, resource/alicloud_redis_tair_instance, resource/alicloud_mongodb_instance and resource/alicloud_rocketmq_instance: return an error when destroying PrePaid instances instead of silently removing them from Terraform state. ([#10672](https://github.com/aliyun/terraform-provider-alicloud/issues/10672))
- resource/alicloud_cloud_monitor_service_metric_alarm_rule: suppress JSON-equivalent resources diffs caused by API-side key reordering. ([#10679](https://github.com/aliyun/terraform-provider-alicloud/issues/10679))

## 1.293.0 (September 17, 2026)

- **New Resource:** `alicloud_event_bridge_event_streaming` ([#10243](https://github.com/aliyun/terraform-provider-alicloud/issues/10243))
- **New Resource:** `alicloud_cms_dataset` ([#10454](https://github.com/aliyun/terraform-provider-alicloud/issues/10454))
- **New Resource:** `alicloud_apig_secret` ([#10462](https://github.com/aliyun/terraform-provider-alicloud/issues/10462))
- **New Resource:** `alicloud_cr_instance_customized_domain` ([#10485](https://github.com/aliyun/terraform-provider-alicloud/issues/10485))
- **New Resource:** `alicloud_ims_user` ([#10515](https://github.com/aliyun/terraform-provider-alicloud/issues/10515))
- **New Resource:** `alicloud_ssl_certificates_service_pca_cert_sync` ([#10554](https://github.com/aliyun/terraform-provider-alicloud/issues/10554))
- **New Data Source:** `alicloud_cms_datasets` ([#10454](https://github.com/aliyun/terraform-provider-alicloud/issues/10454))
- **New Data Source:** `alicloud_esa_lists` ([#10477](https://github.com/aliyun/terraform-provider-alicloud/issues/10477))

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: support distributed pg. ([#10231](https://github.com/aliyun/terraform-provider-alicloud/issues/10231))
- resource/alicloud_realtime_compute_vvp_instance: support auto_renew for subscription instance. ([#10277](https://github.com/aliyun/terraform-provider-alicloud/issues/10277))
- docs: correct instance_metadata_tags available version annotation to v1.291.0. ([#10297](https://github.com/aliyun/terraform-provider-alicloud/issues/10297))
- resource/alicloud_cr_endpoint_acl_policy: normalize endpoint_type to the documented Internet case at the API boundary, accept Internet in config and import IDs, fail fast on malformed import IDs; data-source/alicloud_cr_endpoint_acl_policies: same normalization; data-source/alicloud_cr_endpoint_acl_service: same normalization. ([#10379](https://github.com/aliyun/terraform-provider-alicloud/issues/10379))
- resource/alicloud_instance: support enable_network_encryption. ([#10417](https://github.com/aliyun/terraform-provider-alicloud/issues/10417))
- data-source/alicloud_cloud_firewall_nat_firewalls: expose status and region_no output fields. ([#10418](https://github.com/aliyun/terraform-provider-alicloud/issues/10418))
- resource/alicloud_ecs_snapshot: add configurable wait_until policy. ([#10425](https://github.com/aliyun/terraform-provider-alicloud/issues/10425))
- alicloud: deprecate tags schema helpers without Elem and add WithElements variants. ([#10463](https://github.com/aliyun/terraform-provider-alicloud/issues/10463))
- testcase: upgrade tea-rpc to v1.3.4 and add nil list element regression test. ([#10475](https://github.com/aliyun/terraform-provider-alicloud/issues/10475))
- resource/alicloud_nlb_listener: remove idle_timeout validation upper bound and test 3600. ([#10489](https://github.com/aliyun/terraform-provider-alicloud/issues/10489))
- resource/alicloud_ecs_auto_snapshot_policy: support association type and target tags; data-source/alicloud_ecs_auto_snapshot_policies: support association type and target tags. ([#10498](https://github.com/aliyun/terraform-provider-alicloud/issues/10498))
- service: Added retry strategy for DescribePvtzZoneBasic, DescribePvtzZoneAttachment. ([#10500](https://github.com/aliyun/terraform-provider-alicloud/issues/10500))
- resource/alicloud_ess_alarm: add Throttling.User retry to Read, Update, and Delete paths. ([#10503](https://github.com/aliyun/terraform-provider-alicloud/issues/10503))
- resource/alicloud_oos_parameter: support the write-only attribute value_wo. ([#10505](https://github.com/aliyun/terraform-provider-alicloud/issues/10505))
- data-source/alicloud_privatelink_service: Improves the invoking api method. ([#10512](https://github.com/aliyun/terraform-provider-alicloud/issues/10512))
- resource/alicloud_ims_user: wrap API errors with errs.WrapErrorf. ([#10516](https://github.com/aliyun/terraform-provider-alicloud/issues/10516))
- data-source/alicloud_log_service: remove redundant service activation calls. ([#10555](https://github.com/aliyun/terraform-provider-alicloud/issues/10555))
- docs: add SQLServer 2022/2025 version to RDS documentation. ([#10563](https://github.com/aliyun/terraform-provider-alicloud/issues/10563))
- resource/alicloud_ssl_certificates_service_pca_cert: upload_flag supports Computed. ([#10564](https://github.com/aliyun/terraform-provider-alicloud/issues/10564))
- docs: add framework action alicloud_ssl_certificates_service_pca_cert_sync. ([#10567](https://github.com/aliyun/terraform-provider-alicloud/issues/10567))
- resource/alicloud_ros_stack_group: Changed the field parameters from TypeList to TypeSet. ([#10569](https://github.com/aliyun/terraform-provider-alicloud/issues/10569))
- resource/alicloud_polardb_cluster: tolerate Rebooting status during parameter updates. ([#10571](https://github.com/aliyun/terraform-provider-alicloud/issues/10571))

BUG FIXES:

- resource/alicloud_alikafka_sasl_user: Fixed the error of resource not found during creation; resource/alicloud_alikafka_sasl_acl: Fixed the error of resource not found during creation. ([#10362](https://github.com/aliyun/terraform-provider-alicloud/issues/10362))
- resource/alicloud_kvstore_instance: preserve node_type selection and fix acceptance failures. ([#10416](https://github.com/aliyun/terraform-provider-alicloud/issues/10416))
- resource/alicloud_alb_server_group: Fixed health_check_template_id invalid error. ([#10432](https://github.com/aliyun/terraform-provider-alicloud/issues/10432))
- resource/alicloud_nlb_listener: reject empty strings in certificate_ids and ca_certificate_ids. ([#10473](https://github.com/aliyun/terraform-provider-alicloud/issues/10473))
- resource/alicloud_db_database: confirm deletion; resource/alicloud_db_account_privilege: verify parent; resource/alicloud_rds_account: handle NotFound. ([#10530](https://github.com/aliyun/terraform-provider-alicloud/issues/10530))
- provider: make incrementalWait retry backoff exponential with jitter. ([#10553](https://github.com/aliyun/terraform-provider-alicloud/issues/10553))
- resource/alicloud_elasticsearch_instance: Fixed the panic error caused by kibana_private_security_group_id. ([#10583](https://github.com/aliyun/terraform-provider-alicloud/issues/10583))

## 1.292.0 (September 8, 2026)

- **New Resource:** `alicloud_threat_detection_rd_default_sync_list` ([#10207](https://github.com/aliyun/terraform-provider-alicloud/issues/10207))
- **New Resource:** `alicloud_ehpc_user` ([#10284](https://github.com/aliyun/terraform-provider-alicloud/issues/10284))
- **New Resource:** `alicloud_realtime_compute_member` ([#10309](https://github.com/aliyun/terraform-provider-alicloud/issues/10309))
- **New Resource:** `alicloud_apig_policy` ([#10329](https://github.com/aliyun/terraform-provider-alicloud/issues/10329))
- **New Resource:** `alicloud_apig_source` ([#10332](https://github.com/aliyun/terraform-provider-alicloud/issues/10332))
- **New Resource:** `alicloud_threat_detection_monitor_account` ([#10372](https://github.com/aliyun/terraform-provider-alicloud/issues/10372))
- **New Resource:** `alicloud_realtime_compute_sql_file` ([#10382](https://github.com/aliyun/terraform-provider-alicloud/issues/10382))
- **New Resource:** `alicloud_vpc_route_target_group` ([#10383](https://github.com/aliyun/terraform-provider-alicloud/issues/10383))
- **New Resource:** `alicloud_mongodb_backup` ([#10388](https://github.com/aliyun/terraform-provider-alicloud/issues/10388))
- **New Resource:** `alicloud_threat_detection_attack_path_whitelist` ([#10391](https://github.com/aliyun/terraform-provider-alicloud/issues/10391))
- **New Data Source:** `alicloud_threat_detection_rd_default_sync_list` ([#10207](https://github.com/aliyun/terraform-provider-alicloud/issues/10207))
- **New Data Source:** `alicloud_apig_policies` ([#10329](https://github.com/aliyun/terraform-provider-alicloud/issues/10329))
- **New Data Source:** `alicloud_apig_sources` ([#10332](https://github.com/aliyun/terraform-provider-alicloud/issues/10332))
- **New Data Source:** `alicloud_ehpc_users` ([#10368](https://github.com/aliyun/terraform-provider-alicloud/issues/10368))
- **New Data Source:** `alicloud_realtime_compute_sql_files` ([#10382](https://github.com/aliyun/terraform-provider-alicloud/issues/10382))
- **New Data Source:** `alicloud_vpc_route_target_groups` ([#10383](https://github.com/aliyun/terraform-provider-alicloud/issues/10383))
- **New Data Source:** `alicloud_realtime_compute_members` ([#10386](https://github.com/aliyun/terraform-provider-alicloud/issues/10386))
- **New Data Source:** `alicloud_mongodb_backups` ([#10388](https://github.com/aliyun/terraform-provider-alicloud/issues/10388))
- **New Data Source:** `alicloud_threat_detection_attack_path_whitelists` ([#10391](https://github.com/aliyun/terraform-provider-alicloud/issues/10391))

ENHANCEMENTS:

- resource/alicloud_fcv3_function: data-source/alicloud_fcv3_functions: support registry_config for custom container image registry. ([#10211](https://github.com/aliyun/terraform-provider-alicloud/issues/10211))
- docs: annotate composite import ID composition for 332 resource docs. ([#10267](https://github.com/aliyun/terraform-provider-alicloud/issues/10267))
- resource/alicloud_oss_bucket_object: accept hex content_md5 and convert to base64. ([#10312](https://github.com/aliyun/terraform-provider-alicloud/issues/10312))
- resource/alicloud_message_service_queue: support server-side encryption (SSE). ([#10344](https://github.com/aliyun/terraform-provider-alicloud/issues/10344))
- resource/alicloud_api_gateway_api: support app_code_auth_type. ([#10346](https://github.com/aliyun/terraform-provider-alicloud/issues/10346))
- docs: improve alicloud_kms_secret examples and argument descriptions. ([#10348](https://github.com/aliyun/terraform-provider-alicloud/issues/10348))
- docs: alicloud_oss_bucket_logging - fix example to put ignore_changes on the logging-enabled bucket and clarify enable/disable lifecycle. ([#10351](https://github.com/aliyun/terraform-provider-alicloud/issues/10351))
- resource/alicloud_fcv3_provision_config: wait for async deletion; resource/alicloud_fcv3_function: retry ProvisionConfigExist on delete. ([#10352](https://github.com/aliyun/terraform-provider-alicloud/issues/10352))
- resource/alicloud_ecs_invocation: mark timed as deprecated and update docs. ([#10353](https://github.com/aliyun/terraform-provider-alicloud/issues/10353))
- docs: fix security_group_ids type from List to Set in cs_kubernetes_node_pool. ([#10354](https://github.com/aliyun/terraform-provider-alicloud/issues/10354))
- data-source/alicloud_express_connect_virtual_border_routers: support tags. ([#10359](https://github.com/aliyun/terraform-provider-alicloud/issues/10359))
- data-source/alicloud_ess_scheduled_tasks: support scaling_group_id. ([#10360](https://github.com/aliyun/terraform-provider-alicloud/issues/10360))
- docs: clarify dkms_instance_id semantics and scenario-scoped attribute notes for alicloud_kms_key. ([#10364](https://github.com/aliyun/terraform-provider-alicloud/issues/10364))
- docs: fix missing external_port argument and duplicate status attribute in forward_entries. ([#10365](https://github.com/aliyun/terraform-provider-alicloud/issues/10365))
- data-source/alicloud_enhanced_nat_available_zones: use ZoneId for ids. ([#10367](https://github.com/aliyun/terraform-provider-alicloud/issues/10367))
- docs: document spec valid values and KMS 3.0 upgrade constraint for alicloud_kms_instance. ([#10369](https://github.com/aliyun/terraform-provider-alicloud/issues/10369))
- resource/alicloud_route_entry: retry deletion on InternalError; resource/alicloud_vpc_route_entry: retry deletion on InternalError. ([#10371](https://github.com/aliyun/terraform-provider-alicloud/issues/10371))
- resource/alicloud_cs_kubernetes_node_pool: Added the field resource_pool_options. ([#10374](https://github.com/aliyun/terraform-provider-alicloud/issues/10374))
- resource/alicloud_privatelink_vpc_endpoint_zone: improve delete retry. ([#10383](https://github.com/aliyun/terraform-provider-alicloud/issues/10383))
- resource/alicloud_alb_listener_acl_attachment: Added retry stragety for error code IncorrectStatus.Acl, LockFailed. ([#10393](https://github.com/aliyun/terraform-provider-alicloud/issues/10393))
- resource/alicloud_ram_user: support tags managed via the IMS tagging API. ([#10420](https://github.com/aliyun/terraform-provider-alicloud/issues/10420))
- resource/alicloud_alb_acl_entry_attachment: adds `entries` to manage multiple ACL entries in one resource with batch API calls, and deprecates `entry`. ([#10429](https://github.com/aliyun/terraform-provider-alicloud/issues/10429))
- docs: clarify VPC DNS hostname status. ([#10452](https://github.com/aliyun/terraform-provider-alicloud/issues/10452))

BUG FIXES:

- resource/alicloud_service_mesh_user_permission: fix panic caused by unsafe type assertion on IsRamRole in Read. ([#10361](https://github.com/aliyun/terraform-provider-alicloud/issues/10361))
- resource/alicloud_cr_storage_domain_routing_rule: fix perpetual diff on routes.storage_domain. ([#10375](https://github.com/aliyun/terraform-provider-alicloud/issues/10375))
- data-source/alicloud_slb_load_balancers: fix and expose creation time. ([#10415](https://github.com/aliyun/terraform-provider-alicloud/issues/10415))
- resource/alicloud_alb_acl_entry_attachment: wait for acl Available; resource/alicloud_alb_listener_acl_attachment: wait for acl Available before associating. ([#10428](https://github.com/aliyun/terraform-provider-alicloud/issues/10428))

## 1.291.0 (September 1, 2026)

- **New Resource:** `alicloud_ecd_desktop_group` ([#10230](https://github.com/aliyun/terraform-provider-alicloud/issues/10230))
- **New Resource:** `alicloud_polardb_gateway` ([#10271](https://github.com/aliyun/terraform-provider-alicloud/issues/10271))
- **New Resource:** `alicloud_gpdb_db_extension` ([#10290](https://github.com/aliyun/terraform-provider-alicloud/issues/10290))
- **New Resource:** `alicloud_ens_bucket_lifecycle` ([#10314](https://github.com/aliyun/terraform-provider-alicloud/issues/10314))
- **New Resource:** `alicloud_ens_load_balancer_http_listener` ([#10315](https://github.com/aliyun/terraform-provider-alicloud/issues/10315))
- **New Resource:** `alicloud_sls_metric_store` ([#10317](https://github.com/aliyun/terraform-provider-alicloud/issues/10317))
- **New Resource:** `alicloud_ens_network_route_table` ([#10319](https://github.com/aliyun/terraform-provider-alicloud/issues/10319))
- **New Resource:** `alicloud_ens_load_balancer_udp_listener` ([#10320](https://github.com/aliyun/terraform-provider-alicloud/issues/10320))
- **New Data Source:** `alicloud_ecd_desktop_groups` ([#10230](https://github.com/aliyun/terraform-provider-alicloud/issues/10230))
- **New Data Source:** `alicloud_express_connect_router_express_connect_routers` ([#10289](https://github.com/aliyun/terraform-provider-alicloud/issues/10289))
- **New Data Source:** `alicloud_gpdb_db_extensions` ([#10290](https://github.com/aliyun/terraform-provider-alicloud/issues/10290))
- **New Data Source:** `alicloud_express_connect_router_grant_associations` ([#10292](https://github.com/aliyun/terraform-provider-alicloud/issues/10292))
- **New Data Source:** `alicloud_ens_bucket_lifecycles` ([#10314](https://github.com/aliyun/terraform-provider-alicloud/issues/10314))
- **New Data Source:** `alicloud_sls_metric_stores` ([#10317](https://github.com/aliyun/terraform-provider-alicloud/issues/10317))
- **New Data Source:** `alicloud_ens_network_route_tables` ([#10319](https://github.com/aliyun/terraform-provider-alicloud/issues/10319))
- **New Data Source:** `alicloud_ens_load_balancer_udp_listeners` ([#10320](https://github.com/aliyun/terraform-provider-alicloud/issues/10320))

ENHANCEMENTS:

- resource/alicloud_instance: support instance_metadata_tags attribute. ([#10156](https://github.com/aliyun/terraform-provider-alicloud/issues/10156))
- resource/alicloud_hbr_policy_binding: support app_consistent and snapshot_group in udm_detail. ([#10246](https://github.com/aliyun/terraform-provider-alicloud/issues/10246))
- resource/alicloud_fcv3_custom_domain: support binding HTTPS certificate by id. ([#10265](https://github.com/aliyun/terraform-provider-alicloud/issues/10265))
- resource/alicloud_db_readonly_instance: support general_essd storage type. ([#10302](https://github.com/aliyun/terraform-provider-alicloud/issues/10302))
- docs: correct the Available since version of alicloud_ecd_desktop_group and alicloud_ecd_desktop_groups. ([#10313](https://github.com/aliyun/terraform-provider-alicloud/issues/10313))
- resource/alicloud_cen_bandwidth_package: support South-America geographic region. ([#10325](https://github.com/aliyun/terraform-provider-alicloud/issues/10325))
- resource/alicloud_ecs_disk: Modify default timeout for update operation. ([#10340](https://github.com/aliyun/terraform-provider-alicloud/issues/10340))

BUG FIXES:

- resource/alicloud_pvtz_user_vpc_authorization: fix nil auth_type in resource ID. ([#10295](https://github.com/aliyun/terraform-provider-alicloud/issues/10295))
- resource/alicloud_fcv3_async_invoke_config: Fixed the create error caused by field destination_config. ([#10298](https://github.com/aliyun/terraform-provider-alicloud/issues/10298))
- resource/alicloud_instance: Fixed the unexpected diff of security_enhancement_strategy and credit_specification for imported instances. ([#10307](https://github.com/aliyun/terraform-provider-alicloud/issues/10307))
- resource/alicloud_vpn_gateway: Fixed the issue where multiple VPN gateways were created when deploying alicloud_vpn_gateway. ([#10310](https://github.com/aliyun/terraform-provider-alicloud/issues/10310))
- resource/alicloud_gwlb_server_group: add draining_servers attribute and skip draining/removing servers during removal. ([#10321](https://github.com/aliyun/terraform-provider-alicloud/issues/10321))
- resource/alicloud_security_group_rule: wait for rule visibility and paginate rule list. ([#10336](https://github.com/aliyun/terraform-provider-alicloud/issues/10336))

## 1.290.0 (August 25, 2026)

- **New Resource:** `alicloud_mongodb_sharding_audit_filter` ([#10259](https://github.com/aliyun/terraform-provider-alicloud/issues/10259))
- **New Data Source:** `alicloud_mongodb_sharding_audit_filters` ([#10259](https://github.com/aliyun/terraform-provider-alicloud/issues/10259))

ENHANCEMENTS:

- resource/alicloud_ots_instance: support HTTP proxy for tablestore client; testcase: verify proxy routing. ([#10224](https://github.com/aliyun/terraform-provider-alicloud/issues/10224))
- resource/alicloud_ecs_disk: defer BurstingEnabled until cloud_auto on ESSD->AutoPL. ([#10235](https://github.com/aliyun/terraform-provider-alicloud/issues/10235))
- resource/alicloud_log_store: use UpdateMetricStoreV2 for metric updates. ([#10248](https://github.com/aliyun/terraform-provider-alicloud/issues/10248))
- resource/alicloud_hbr_policy: support SECURITY rule_type for immutable backup. ([#10249](https://github.com/aliyun/terraform-provider-alicloud/issues/10249))

BUG FIXES:

- resource/alicloud_polardb_cluster: fix auto renew attribute error code. ([#10261](https://github.com/aliyun/terraform-provider-alicloud/issues/10261))
- resource/alicloud_kms_instance: pair vswitch_ids with zone_ids by position. ([#10283](https://github.com/aliyun/terraform-provider-alicloud/issues/10283))

## 1.289.0 (August 17, 2026)

- **New Resource:** `alicloud_redis_global_security_ip_group` ([#10094](https://github.com/aliyun/terraform-provider-alicloud/issues/10094))
- **New Resource:** `alicloud_cms_event_notify_policy` ([#10129](https://github.com/aliyun/terraform-provider-alicloud/issues/10129))
- **New Resource:** `alicloud_cr_artifact_subscription_rule` ([#10144](https://github.com/aliyun/terraform-provider-alicloud/issues/10144))
- **New Resource:** `alicloud_cr_internet_endpoint` ([#10170](https://github.com/aliyun/terraform-provider-alicloud/issues/10170))
- **New Data Source:** `alicloud_redis_global_security_ip_groups` ([#10094](https://github.com/aliyun/terraform-provider-alicloud/issues/10094))
- **New Data Source:** `alicloud_cms_event_notify_policies` ([#10129](https://github.com/aliyun/terraform-provider-alicloud/issues/10129))
- **New Data Source:** `alicloud_cr_artifact_subscription_rules` ([#10144](https://github.com/aliyun/terraform-provider-alicloud/issues/10144))
- **New Data Source:** `alicloud_cr_internet_endpoint` ([#10170](https://github.com/aliyun/terraform-provider-alicloud/issues/10170))
- **New Data Source:** `alicloud_ens_security_groups` ([#10185](https://github.com/aliyun/terraform-provider-alicloud/issues/10185))

ENHANCEMENTS:

- resource/alicloud_kvstore_instance: pass MajorVersion on local-disk spec change. ([#10016](https://github.com/aliyun/terraform-provider-alicloud/issues/10016))
- resource/alicloud_mongodb_instance: support named security IP groups; resource/alicloud_mongodb_sharding_instance: support named security IP groups. ([#10020](https://github.com/aliyun/terraform-provider-alicloud/issues/10020))
- resource/alicloud_instance: retry auto renew modification on transient charge type errors. ([#10023](https://github.com/aliyun/terraform-provider-alicloud/issues/10023))
- resource/alicloud_cloud_storage_gateway_gateway_file_share: return error when create task lookup fails. ([#10027](https://github.com/aliyun/terraform-provider-alicloud/issues/10027))
- resource/alicloud_alidns_cloud_gtm_monitor_template: fix evaluation_count enum to reject 0. ([#10101](https://github.com/aliyun/terraform-provider-alicloud/issues/10101))
- resource/alicloud_alidns_cloud_gtm_monitor_template: drop 0 from failure_rate enum. ([#10102](https://github.com/aliyun/terraform-provider-alicloud/issues/10102))
- resource/alicloud_gpdb_instance: support status to pause or resume a Serverless instance. ([#10117](https://github.com/aliyun/terraform-provider-alicloud/issues/10117))
- docs: fix router_id description incorrectly stating region ID. ([#10134](https://github.com/aliyun/terraform-provider-alicloud/issues/10134))
- resource/alicloud_gpdb_instance: support modifying serverless_resource and cache_storage_size in place. ([#10138](https://github.com/aliyun/terraform-provider-alicloud/issues/10138))
- resource/alicloud_security_group_rule: stabilize cross-account owner IDs. ([#10142](https://github.com/aliyun/terraform-provider-alicloud/issues/10142))
- resource/alicloud_rds_ddr_instance: skip CheckCreateDdrDBInstance pre-check for cloud disk types. ([#10143](https://github.com/aliyun/terraform-provider-alicloud/issues/10143))
- resource/alicloud_config_aggregate_config_rule: support exclude_tags_scope. ([#10146](https://github.com/aliyun/terraform-provider-alicloud/issues/10146))
- resource/alicloud_dts_synchronization_job: support VPC NAT vSwitch arguments; resource/alicloud_dts_migration_job: support VPC NAT vSwitch arguments. ([#10154](https://github.com/aliyun/terraform-provider-alicloud/issues/10154))
- docs: correct cidr_ip default description for alicloud_security_group_rule. ([#10159](https://github.com/aliyun/terraform-provider-alicloud/issues/10159))
- resource/alicloud_cr_endpoint_acl_policy: wait for endpoint RUNNING before ACL creation and await entry propagation in Create path; data-source/alicloud_cr_ee_instances: keep instances without endpoint support. ([#10170](https://github.com/aliyun/terraform-provider-alicloud/issues/10170))
- resource/alicloud_oss_bucket_object: rebuild after out-of-band delete. ([#10172](https://github.com/aliyun/terraform-provider-alicloud/issues/10172))
- resource/alicloud_image: wait for Usable=true instead of Status=Available on create. ([#10176](https://github.com/aliyun/terraform-provider-alicloud/issues/10176))
- resource/alicloud_ens_security_group: add permissions support. ([#10185](https://github.com/aliyun/terraform-provider-alicloud/issues/10185))
- resource/alicloud_vpn_gateway_vpn_attachment: support tunnel_bandwidth; data-source/alicloud_vpn_gateway_vpn_attachments: support tunnel_bandwidth; resource/alicloud_vpn_gateway_vco_route: wait for deletion. ([#10188](https://github.com/aliyun/terraform-provider-alicloud/issues/10188))
- resource/alicloud_polardb_cluster: support TDE automatic key rotation. ([#10191](https://github.com/aliyun/terraform-provider-alicloud/issues/10191))
- docs: document alikafka_instance serverless spec_type and reserved capacity minimums. ([#10193](https://github.com/aliyun/terraform-provider-alicloud/issues/10193))
- resource/alicloud_hbr_policy: support immutable backup lock for rules. ([#10194](https://github.com/aliyun/terraform-provider-alicloud/issues/10194))
- data-source/alicloud_nas_file_systems: add file_system_type input filter; data-source/alicloud_nas_access_groups: add cpfs enum. ([#10195](https://github.com/aliyun/terraform-provider-alicloud/issues/10195))
- resource/alicloud_click_house_db_cluster: support version 26.3. ([#10199](https://github.com/aliyun/terraform-provider-alicloud/issues/10199))
- resource/alicloud_data_works_project_member: treat GetProjectMember error code 400010 as member not found. ([#10201](https://github.com/aliyun/terraform-provider-alicloud/issues/10201))
- resource/alicloud_route_entry: serialize create/delete and stop abandoned retry from creating after failure. ([#10208](https://github.com/aliyun/terraform-provider-alicloud/issues/10208))
- resource/alicloud_config_delivery: export delivery_channel_id computed attribute. ([#10212](https://github.com/aliyun/terraform-provider-alicloud/issues/10212))
- docs: add serverless provisioned (reserved + elastic) billing example for amqp_instance. ([#10215](https://github.com/aliyun/terraform-provider-alicloud/issues/10215))
- resource/alicloud_instance: support replacing the instance when image_id changes. ([#10217](https://github.com/aliyun/terraform-provider-alicloud/issues/10217))
- resource/alicloud_api_gateway_vpc_access: support vpc_target_host_name. ([#10218](https://github.com/aliyun/terraform-provider-alicloud/issues/10218))

BUG FIXES:

- resource/alicloud_drds_instance: fix panic on empty VIP list in Read. ([#9981](https://github.com/aliyun/terraform-provider-alicloud/issues/9981))
- resource/alicloud_alb_rule: fix remove_header_config being dropped on create. ([#10190](https://github.com/aliyun/terraform-provider-alicloud/issues/10190))
- docs: db_backup_policy; resource/alicloud_db_backup_policy: fix backup_retention_period being ignored when set to 7. ([#10197](https://github.com/aliyun/terraform-provider-alicloud/issues/10197))
- resource/alicloud_oss_bucket_cname: fix acceptance tests and stop discarding OSS API errors. ([#10209](https://github.com/aliyun/terraform-provider-alicloud/issues/10209))

## 1.288.0 (August 6, 2026)

- **New Resource:** `alicloud_esa_routine_code_deployment` ([#10035](https://github.com/aliyun/terraform-provider-alicloud/issues/10035))
- **New Resource:** `alicloud_ssl_certificates_service_instance` ([#10113](https://github.com/aliyun/terraform-provider-alicloud/issues/10113))
- **New Resource:** `alicloud_ssl_certificates_service_certificate_apply` ([#10115](https://github.com/aliyun/terraform-provider-alicloud/issues/10115))
- **New Resource:** `alicloud_ssl_certificates_service_certificate_validation` ([#10120](https://github.com/aliyun/terraform-provider-alicloud/issues/10120))
- **New Resource:** `alicloud_ssl_certificates_service_instance_certificate` ([#10121](https://github.com/aliyun/terraform-provider-alicloud/issues/10121))
- **New Data Source:** `alicloud_esa_routine_code_versions` ([#10035](https://github.com/aliyun/terraform-provider-alicloud/issues/10035))
- **New Data Source:** `alicloud_ssl_certificates_service_instances` ([#10113](https://github.com/aliyun/terraform-provider-alicloud/issues/10113))
- **New Data Source:** `alicloud_ssl_certificates_service_instance_certificates` ([#10121](https://github.com/aliyun/terraform-provider-alicloud/issues/10121))

ENHANCEMENTS:

- resource/alicloud_cs_kubernetes_node_pool: support modify containerd_config. ([#9665](https://github.com/aliyun/terraform-provider-alicloud/issues/9665))
- resource/alicloud_db_backup_policy: Added enable_pitr_protection and inc_backup_interval, optimized backup_interval and backup_retention_period. ([#9898](https://github.com/aliyun/terraform-provider-alicloud/issues/9898))
- testcase: tolerate externally deleted role user in alicloud_max_compute_role_user_attachment Read. ([#10009](https://github.com/aliyun/terraform-provider-alicloud/issues/10009))
- resource/alicloud_esa_routine: support code lifecycle. ([#10035](https://github.com/aliyun/terraform-provider-alicloud/issues/10035))
- resource/alicloud_gpdb_instance: support ServerlessPro instance mode. ([#10073](https://github.com/aliyun/terraform-provider-alicloud/issues/10073))
- resource/alicloud_ess_alb_server_group_attachment: add retry error code. ([#10084](https://github.com/aliyun/terraform-provider-alicloud/issues/10084))
- resource/alicloud_route_entry: recover create when create result is ambiguous or duplicate. ([#10092](https://github.com/aliyun/terraform-provider-alicloud/issues/10092))
- docs: add lifecycle ignore_changes example for oss_bucket_acl. ([#10103](https://github.com/aliyun/terraform-provider-alicloud/issues/10103))
- docs: resource/alicloud_db_backup_policy: skip backup_interval for unsupported MySQL instances. ([#10112](https://github.com/aliyun/terraform-provider-alicloud/issues/10112))
- resource/alicloud_gpdb_instance: support modifying payment_type between PayAsYouGo and Subscription. ([#10114](https://github.com/aliyun/terraform-provider-alicloud/issues/10114))
- resource/alicloud_gpdb_instance: support upgrading the minor version of an instance. ([#10119](https://github.com/aliyun/terraform-provider-alicloud/issues/10119))
- resource/alicloud_ehpc_cluster_v2: add cluster description, quotas, tags, queues and scale/monitor/scheduler specs. ([#10123](https://github.com/aliyun/terraform-provider-alicloud/issues/10123))
- resource/alicloud_cloud_monitor_service_metric_alarm_rule: Added the field targets. ([#10126](https://github.com/aliyun/terraform-provider-alicloud/issues/10126))
- docs: Remove apig_environment. ([#10127](https://github.com/aliyun/terraform-provider-alicloud/issues/10127))
- docs: Optimized the example for hbr_oss_backup_plan. ([#10128](https://github.com/aliyun/terraform-provider-alicloud/issues/10128))
- resource/alicloud_cr_ee_instance: Added the field tags; data-source/alicloud_cr_ee_instances: Added the field tags; testcase/alicloud_cr_ee_instance: Fixed the RAM policy scope of the custom OSS bucket case. ([#10130](https://github.com/aliyun/terraform-provider-alicloud/issues/10130))
- resource/alicloud_oss_bucket_acl: handle pointer ACL responses; testcase: cover SPI parsing. ([#10132](https://github.com/aliyun/terraform-provider-alicloud/issues/10132))
- resource/alicloud_amqp_virtual_host: retry the transient instance-not-ready error on create. ([#10147](https://github.com/aliyun/terraform-provider-alicloud/issues/10147))

BUG FIXES:

- resource/alicloud_ssl_certificates_service_instance: Fixed the refund failure when deleting a freshly created instance. ([#10115](https://github.com/aliyun/terraform-provider-alicloud/issues/10115))
- resource/alicloud_ram_policy: fix force delete leaving orphaned policies. ([#10124](https://github.com/aliyun/terraform-provider-alicloud/issues/10124))
- resource/alicloud_ram_role: fix force delete leaving orphaned roles. ([#10124](https://github.com/aliyun/terraform-provider-alicloud/issues/10124))
- resource/alicloud_oos_secret_parameter: fix tags read returning tag bindings of other secret parameters. ([#10131](https://github.com/aliyun/terraform-provider-alicloud/issues/10131))
- resource/alicloud_kms_value_added_service: fix recreating on every plan. ([#10139](https://github.com/aliyun/terraform-provider-alicloud/issues/10139))
- provider: normalize OSS gateway responses; testcase: add OSS gateway regression test. ([#10148](https://github.com/aliyun/terraform-provider-alicloud/issues/10148))

## 1.287.0 (August 03, 2026)

- **New Resource:** `alicloud_ssl_certificates_service_contact` ([#9993](https://github.com/aliyun/terraform-provider-alicloud/issues/9993))
- **New Resource:** `alicloud_apig_service` ([#10010](https://github.com/aliyun/terraform-provider-alicloud/issues/10010))
- **New Resource:** `alicloud_polardb_dynamo_table` ([#10021](https://github.com/aliyun/terraform-provider-alicloud/issues/10021))
- **New Resource:** `alicloud_polardb_dynamo_item` ([#10021](https://github.com/aliyun/terraform-provider-alicloud/issues/10021))
- **New Resource:** `alicloud_apig_route` ([#10030](https://github.com/aliyun/terraform-provider-alicloud/issues/10030))
- **New Resource:** `alicloud_apig_ai_model_provider` ([#10037](https://github.com/aliyun/terraform-provider-alicloud/issues/10037))
- **New Resource:** `alicloud_message_service_account_logging` ([#10083](https://github.com/aliyun/terraform-provider-alicloud/issues/10083))
- **New Resource:** `alicloud_resource_manager_resource_group_settings` ([#10098](https://github.com/aliyun/terraform-provider-alicloud/issues/10098))
- **New Data Source:** `alicloud_ssl_certificates_service_contacts` ([#9993](https://github.com/aliyun/terraform-provider-alicloud/issues/9993))
- **New Data Source:** `alicloud_apig_services` ([#10010](https://github.com/aliyun/terraform-provider-alicloud/issues/10010))
- **New Data Source:** `alicloud_apig_routes` ([#10030](https://github.com/aliyun/terraform-provider-alicloud/issues/10030))
- **New Data Source:** `alicloud_apig_ai_model_providers` ([#10037](https://github.com/aliyun/terraform-provider-alicloud/issues/10037))

ENHANCEMENTS:

- resource/alicloud_kvstore_instance: support replica counts. ([#9908](https://github.com/aliyun/terraform-provider-alicloud/issues/9908))
- resource/alicloud_vpc: deprecate classic_link_enabled. ([#9968](https://github.com/aliyun/terraform-provider-alicloud/issues/9968))
- resource/alicloud_privatelink_vpc_endpoint_service: support the resource field to associate service resources at creation. ([#9983](https://github.com/aliyun/terraform-provider-alicloud/issues/9983))
- resource/alicloud_gpdb_instance: support backup_id. ([#9988](https://github.com/aliyun/terraform-provider-alicloud/issues/9988))
- resource/alicloud_log_audit: preserve missing display name. ([#10007](https://github.com/aliyun/terraform-provider-alicloud/issues/10007))
- resource/alicloud_redis_tair_instance: support config attribute. ([#10018](https://github.com/aliyun/terraform-provider-alicloud/issues/10018))
- resource/alicloud_polardb_account: modify account type. ([#10021](https://github.com/aliyun/terraform-provider-alicloud/issues/10021))
- resource/alicloud_cs_managed_kubernetes: support control_plane_endpoints_config. ([#10025](https://github.com/aliyun/terraform-provider-alicloud/issues/10025))
- resource/alicloud_ess_attachment: fix always false condition. ([#10028](https://github.com/aliyun/terraform-provider-alicloud/issues/10028))
- data-source/alicloud_ess_scaling_rules: fix loss of root cause. ([#10033](https://github.com/aliyun/terraform-provider-alicloud/issues/10033))
- resource/alicloud_db_instance: support force_delete to destroy Subscription instances. ([#10036](https://github.com/aliyun/terraform-provider-alicloud/issues/10036))
- resource/alicloud_sls_index: suppress API default diffs. ([#10041](https://github.com/aliyun/terraform-provider-alicloud/issues/10041))
- resource/alicloud_amqp_instance: support storage encryption. ([#10042](https://github.com/aliyun/terraform-provider-alicloud/issues/10042))
- docs: support setting skip_region_validation by the ALICLOUD_SKIP_REGION_VALIDATION environment variable. ([#10047](https://github.com/aliyun/terraform-provider-alicloud/issues/10047))
- docs: expand short field descriptions in alicloud_apig_route to meet doc-check thresholds. ([#10048](https://github.com/aliyun/terraform-provider-alicloud/issues/10048))
- resource/alicloud_ecs_disk: deprecate enable_auto_snapshot. ([#10054](https://github.com/aliyun/terraform-provider-alicloud/issues/10054))
- resource/alicloud_oss_bucket: skip DeleteObjectVersions when no objects to delete during force_destroy. ([#10063](https://github.com/aliyun/terraform-provider-alicloud/issues/10063))
- resource/alicloud_gwlb_listener: support tcp_idle_timeout. ([#10072](https://github.com/aliyun/terraform-provider-alicloud/issues/10072))
- resource/alicloud_gwlb_server_group: support server_failover_mode. ([#10078](https://github.com/aliyun/terraform-provider-alicloud/issues/10078))
- resource/alicloud_pvtz_zone: support dns_group (NORMAL_ZONE/FAST_ZONE). ([#10089](https://github.com/aliyun/terraform-provider-alicloud/issues/10089))
- resource/alicloud_dts_migration_job: support source_endpoint_ssl and destination_endpoint_ssl. ([#10099](https://github.com/aliyun/terraform-provider-alicloud/issues/10099))
- resource/alicloud_dts_synchronization_job: support source_endpoint_ssl and destination_endpoint_ssl. ([#10099](https://github.com/aliyun/terraform-provider-alicloud/issues/10099))
- provider: add support for na-south-1 region validation. ([#10105](https://github.com/aliyun/terraform-provider-alicloud/issues/10105))

BUG FIXES:

- resource/alicloud_ram_security_preference: fix login_network_masks and login_session_duration being cleared by updating the other attributes. ([#10051](https://github.com/aliyun/terraform-provider-alicloud/issues/10051))
- resource/alicloud_polardb_cluster: fix kms and tde bug. ([#10065](https://github.com/aliyun/terraform-provider-alicloud/issues/10065))
- resource/alicloud_db_backup_policy: skip BackupInterval for Basic-edition DB backup policy. ([#10067](https://github.com/aliyun/terraform-provider-alicloud/issues/10067))
- resource/alicloud_alikafka_instance: fix panic on empty serverless_config/confluent_config block. ([#10081](https://github.com/aliyun/terraform-provider-alicloud/issues/10081))

## 1.286.0 (July 24, 2026)

- **New Resource:** `alicloud_apig_domain` ([#9910](https://github.com/aliyun/terraform-provider-alicloud/issues/9910))
- **New Resource:** `alicloud_apig_plugin` ([#9965](https://github.com/aliyun/terraform-provider-alicloud/issues/9965))
- **New Resource:** `alicloud_gpdb_api_key` ([#9972](https://github.com/aliyun/terraform-provider-alicloud/issues/9972))
- **New Resource:** `alicloud_ram_access_key_policy` ([#9978](https://github.com/aliyun/terraform-provider-alicloud/issues/9978))
- **New Resource:** `alicloud_ssl_certificates_service_company` ([#9991](https://github.com/aliyun/terraform-provider-alicloud/issues/9991))
- **New Resource:** `alicloud_nas_log_analysis` ([#10004](https://github.com/aliyun/terraform-provider-alicloud/issues/10004))
- **New Data Source:** `alicloud_apig_gateways` ([#9905](https://github.com/aliyun/terraform-provider-alicloud/issues/9905))
- **New Data Source:** `alicloud_apig_domains` ([#9910](https://github.com/aliyun/terraform-provider-alicloud/issues/9910))
- **New Data Source:** `alicloud_apig_plugins` ([#9965](https://github.com/aliyun/terraform-provider-alicloud/issues/9965))
- **New Data Source:** `alicloud_gpdb_api_keys` ([#9972](https://github.com/aliyun/terraform-provider-alicloud/issues/9972))
- **New Data Source:** `alicloud_ram_access_key_policy` ([#9978](https://github.com/aliyun/terraform-provider-alicloud/issues/9978))
- **New Data Source:** `alicloud_ssl_certificates_service_companies` ([#9991](https://github.com/aliyun/terraform-provider-alicloud/issues/9991))
- **New Data Source:** `alicloud_nas_log_analyses` ([#10004](https://github.com/aliyun/terraform-provider-alicloud/issues/10004))

ENHANCEMENTS:

- resource/alicloud_apig_http_api: support ai_protocols, deploy_configs, enable_auth, model_category. ([#9895](https://github.com/aliyun/terraform-provider-alicloud/issues/9895))
- resource/alicloud_apig_gateway: regenerate. ([#9905](https://github.com/aliyun/terraform-provider-alicloud/issues/9905))
- resource/alicloud_nat_gateway: support availability_mode (CrossAZ/SingleAZ). ([#9924](https://github.com/aliyun/terraform-provider-alicloud/issues/9924))
- docs: use non-deprecated role_name/assume_role_policy_document in ram_role_policy_attachment example. ([#9947](https://github.com/aliyun/terraform-provider-alicloud/issues/9947))
- resource/alicloud_db_instance: fix upgrade for rds sqlserver. ([#9956](https://github.com/aliyun/terraform-provider-alicloud/issues/9956))
- resource/alicloud_ecs_launch_template: validate http_put_response_hop_limit range 1-64. ([#9960](https://github.com/aliyun/terraform-provider-alicloud/issues/9960))
- docs: fix S4 documentation gaps across ram_role, vpc, vswitch, security_group resources. ([#9963](https://github.com/aliyun/terraform-provider-alicloud/issues/9963))
- resource/alicloud_redis_tair_instance: add maintain_start_time and maintain_end_time. ([#9964](https://github.com/aliyun/terraform-provider-alicloud/issues/9964))
- resource/alicloud_api_gateway_api: ignore content_type_value when content_type_category = CLIENT. ([#9966](https://github.com/aliyun/terraform-provider-alicloud/issues/9966))
- resource/alicloud_cloud_firewall_address_book: Supported group_type set to asset, assetIpv6; Added the field asset_member_uids, asset_region_resource_types, address_list_count, reference_count; data-source/alicloud_cloud_firewall_address_books: Added the field asset_member_uids, asset_region_resource_types, address_list_count, reference_count. ([#9967](https://github.com/aliyun/terraform-provider-alicloud/issues/9967))
- resource/alicloud_arms_prometheus: support duration, archive_duration and payment_type. ([#9975](https://github.com/aliyun/terraform-provider-alicloud/issues/9975))
- resource/alicloud_bastionhost_user: add RemoteDNChanged status. ([#9987](https://github.com/aliyun/terraform-provider-alicloud/issues/9987))
- resource/alicloud_event_bridge_rule: add ApacheKafkaSelf target type. ([#9989](https://github.com/aliyun/terraform-provider-alicloud/issues/9989))
- testcase: resolve default profile path cross-platform via homedir.Dir. ([#9990](https://github.com/aliyun/terraform-provider-alicloud/issues/9990))
- docs: update Version 2 upgrade guide for runtime output references and CR resource deprecations. ([#9994](https://github.com/aliyun/terraform-provider-alicloud/issues/9994))
- docs: add length and prefix constraints for vswitch_name. ([#9997](https://github.com/aliyun/terraform-provider-alicloud/issues/9997))
- docs: fix type annotation typo Intl to Int for escalations.warn.times. ([#9999](https://github.com/aliyun/terraform-provider-alicloud/issues/9999))
- resource/alicloud_cs_serverless_kubernetes: support secret encryption. ([#10022](https://github.com/aliyun/terraform-provider-alicloud/issues/10022))
- docs: alicloud_nas_file_system clarify vpc_id/vswitch_id network configuration rules. ([#10024](https://github.com/aliyun/terraform-provider-alicloud/issues/10024))

BUG FIXES:

- resource/alicloud_esa_kv: fix id parsing for keys containing colons. ([#9950](https://github.com/aliyun/terraform-provider-alicloud/issues/9950))
- resource/alicloud_db_instance: fix panic when DescribeParameters has no ParamGroupInfo. ([#9970](https://github.com/aliyun/terraform-provider-alicloud/issues/9970))
- resource/alicloud_redis_tair_instance: fix TDE read for instances that do not support TDE. ([#9977](https://github.com/aliyun/terraform-provider-alicloud/issues/9977))
- resource/alicloud_rocketmq_instance: fix BSS region lookup and stabilize acc tests. ([#9992](https://github.com/aliyun/terraform-provider-alicloud/issues/9992))

## 1.285.0 (July 10, 2026)

- **New Resource:** `alicloud_cloud_monitor_service_metric_alarm_rule` ([#9876](https://github.com/aliyun/terraform-provider-alicloud/issues/9876))
- **New Resource:** `alicloud_das_sql_log_config` ([#9917](https://github.com/aliyun/terraform-provider-alicloud/issues/9917))
- **New Resource:** `alicloud_cms_alert_rule_v2` ([#9923](https://github.com/aliyun/terraform-provider-alicloud/issues/9923))
- **New Resource:** `alicloud_cr_artifact_lifecycle_rule` ([#9926](https://github.com/aliyun/terraform-provider-alicloud/issues/9926))
- **New Resource:** `alicloud_apig_plugin_class` ([#9944](https://github.com/aliyun/terraform-provider-alicloud/issues/9944))
- **New Data Source:** `alicloud_das_sql_log_configs` ([#9917](https://github.com/aliyun/terraform-provider-alicloud/issues/9917))
- **New Data Source:** `alicloud_drds_polardbx_instances` ([#9918](https://github.com/aliyun/terraform-provider-alicloud/issues/9918))
- **New Data Source:** `alicloud_cms_alert_rules_v2` ([#9923](https://github.com/aliyun/terraform-provider-alicloud/issues/9923))
- **New Data Source:** `alicloud_cr_artifact_lifecycle_rules` ([#9926](https://github.com/aliyun/terraform-provider-alicloud/issues/9926))
- **New Data Source:** `alicloud_express_connect_router_vbr_child_instances` ([#9932](https://github.com/aliyun/terraform-provider-alicloud/issues/9932))
- **New Data Source:** `alicloud_express_connect_router_tr_associations` ([#9943](https://github.com/aliyun/terraform-provider-alicloud/issues/9943))
- **New Data Source:** `alicloud_apig_plugin_classes` ([#9944](https://github.com/aliyun/terraform-provider-alicloud/issues/9944))
- **New Data Source:** `alicloud_express_connect_router_vpc_associations` ([#9953](https://github.com/aliyun/terraform-provider-alicloud/issues/9953))

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: support target minor version. ([#9911](https://github.com/aliyun/terraform-provider-alicloud/issues/9911))
- resource/alicloud_esa_routine: , resource/alicloud_esa_routine_related_record: , resource/alicloud_esa_routine_route: retry LockFailed on concurrent writes. ([#9916](https://github.com/aliyun/terraform-provider-alicloud/issues/9916))
- resource/alicloud_drds_polardbx_instance: support ModifyDBInstanceClass. ([#9918](https://github.com/aliyun/terraform-provider-alicloud/issues/9918))
- resource/alicloud_amqp_instance: Added the field auth_model. ([#9919](https://github.com/aliyun/terraform-provider-alicloud/issues/9919))
- resource/alicloud_polardb_endpoint: support dynamodb endpoint resource/alicloud_polardb_account: support dynamodb account. ([#9931](https://github.com/aliyun/terraform-provider-alicloud/issues/9931))
- resource/alicloud_ram_user_group_attachment: handle 409 already-exists, paginate describe, wait for state. ([#9945](https://github.com/aliyun/terraform-provider-alicloud/issues/9945))
- resource/alicloud_cdn_domain_config: Fixed the diff error caused by field function_args. ([#9951](https://github.com/aliyun/terraform-provider-alicloud/issues/9951))
- data-source/alicloud_cloud_monitor_service_metric_alarm_rules: regenerate from CMS IDL. ([#9876](https://github.com/aliyun/terraform-provider-alicloud/issues/9876))
- data-source/alicloud_das_sql_log_configs: address review feedback. ([#9927](https://github.com/aliyun/terraform-provider-alicloud/issues/9927))
- data-source/alicloud_vpn_gateways: add gateway_type filter and fix panic on enhanced gateways. ([#9930](https://github.com/aliyun/terraform-provider-alicloud/issues/9930))
- data-source/alicloud_alikafka_sasl_acls: Added the field id. ([#9940](https://github.com/aliyun/terraform-provider-alicloud/issues/9940))
- docs: fix vpc_route_entry example / cdn_real_time_log_delivery import / hbr_cross_account API links. ([#9934](https://github.com/aliyun/terraform-provider-alicloud/issues/9934))
- docs: fix RepeatType value descriptions from Permit/normal to Permanent in cloud_firewall_nat_firewall_control_policy. ([#9957](https://github.com/aliyun/terraform-provider-alicloud/issues/9957))

BUG FIXES:

- resource/alicloud_vpc: fix dns_hostname_status validation to reject read-only value MODIFYING. ([#9922](https://github.com/aliyun/terraform-provider-alicloud/issues/9922))
- resource/alicloud_redis_tair_instance: fix perpetual diff when security_group_id contains multiple comma-separated security groups. ([#9954](https://github.com/aliyun/terraform-provider-alicloud/issues/9954))

## 1.284.0 (July 2, 2026)

- **New Resource:** `alicloud_resource_manager_handshake_acceptance` ([#9907](https://github.com/aliyun/terraform-provider-alicloud/issues/9907))
- **New Resource:** `alicloud_oss_bucket_inventory` ([#9913](https://github.com/aliyun/terraform-provider-alicloud/issues/9913))
- **New Data Source:** `alicloud_oss_bucket_inventories` ([#9913](https://github.com/aliyun/terraform-provider-alicloud/issues/9913))

ENHANCEMENTS:

- provider: add support for ap-southeast-8 region validation. ([#9909](https://github.com/aliyun/terraform-provider-alicloud/issues/9909))
- resource/alicloud_instance: Added the field network_interface_id, source_dest_check, network_interfaces.source_dest_check. ([#9897](https://github.com/aliyun/terraform-provider-alicloud/issues/9897))
- resource/alicloud_mongodb_audit_policy: support service_type and hot_storage_period; data-source/alicloud_mongodb_audit_policies: support service_type, storage_period and hot_storage_period. ([#9899](https://github.com/aliyun/terraform-provider-alicloud/issues/9899))
- resource/alicloud_oos_execution: support tags attribute; data-source/alicloud_oos_executions: support tags attribute. ([#9901](https://github.com/aliyun/terraform-provider-alicloud/issues/9901))
- resource/alicloud_polardb_aicluster: support conn string and api key. ([#9902](https://github.com/aliyun/terraform-provider-alicloud/issues/9902))
- resource/alicloud_bastionhost_instance: Add bandwidth validation. ([#9903](https://github.com/aliyun/terraform-provider-alicloud/issues/9903))
- resource/alicloud_resource_manager_handshake: remove accepted account. ([#9907](https://github.com/aliyun/terraform-provider-alicloud/issues/9907))
- docs: wafv3_defense_rule - list in-list and not-in-list op_value enums. ([#9904](https://github.com/aliyun/terraform-provider-alicloud/issues/9904))

BUG FIXES:

- resource/alicloud_ess_scaling_configuration: Ensure system_disk_size is not updated to 0. ([#9859](https://github.com/aliyun/terraform-provider-alicloud/issues/9859))
- resource/alicloud_schedulerx_job: fix panic on empty contact_info block in job_monitor_info. ([#9912](https://github.com/aliyun/terraform-provider-alicloud/issues/9912))

## 1.283.0 (June 29, 2026)

- **New Resource:** `alicloud_wafv3_address_book` ([#9874](https://github.com/aliyun/terraform-provider-alicloud/issues/9874))
- **New Resource:** `alicloud_threat_detection_service_linked_role` ([#9888](https://github.com/aliyun/terraform-provider-alicloud/issues/9888))
- **New Resource:** `alicloud_resource_manager_resource_directory_sharing` ([#9890](https://github.com/aliyun/terraform-provider-alicloud/issues/9890))
- **New Data Source:** `alicloud_wafv3_address_book` ([#9874](https://github.com/aliyun/terraform-provider-alicloud/issues/9874))
- **New Data Source:** `alicloud_wafv3_defense_rules` ([#9883](https://github.com/aliyun/terraform-provider-alicloud/issues/9883))

ENHANCEMENTS:

- provider: widen configuration_source length limit to 1024. ([#9877](https://github.com/aliyun/terraform-provider-alicloud/issues/9877))
- resource/alicloud_esa_origin_pool: Added the field origins.ip_version_policy. ([#9891](https://github.com/aliyun/terraform-provider-alicloud/issues/9891))
- resource/alicloud_esa_transport_layer_application: Fixed the int overflow bug in field application_id; Improved alicloud_esa_transport_layer_application testcase. ([#9762](https://github.com/aliyun/terraform-provider-alicloud/issues/9762))
- resource/alicloud_cloud_firewall_instance: add auto_asset_protection. ([#9854](https://github.com/aliyun/terraform-provider-alicloud/issues/9854))
- resource/alicloud_alikafka_sasl_acl: Added retry strategy for error code BIZ_FIND_CONSUMER_GROUP_INFO_ERROR. ([#9856](https://github.com/aliyun/terraform-provider-alicloud/issues/9856))
- resource/alicloud_message_service_queue: Added the field queue_type. ([#9860](https://github.com/aliyun/terraform-provider-alicloud/issues/9860))
- resource/alicloud_instance: Aadd support for enable_high_density_mode. ([#9862](https://github.com/aliyun/terraform-provider-alicloud/issues/9862))
- resource/alicloud_message_service_topic: Added the field topic_type. ([#9863](https://github.com/aliyun/terraform-provider-alicloud/issues/9863))
- resource/alicloud_db_instance: Retry on IncorrectDBInstanceState and OperationDenied.DBInstanceStatus. ([#9865](https://github.com/aliyun/terraform-provider-alicloud/issues/9865))
- resource/alicloud_cr_ee_repo: support tag_immutability attribute. ([#9867](https://github.com/aliyun/terraform-provider-alicloud/issues/9867))
- resource/alicloud_amqp_instance: support serverless_switch and tags; data-source/alicloud_amqp_instances: support serverless_switch. ([#9870](https://github.com/aliyun/terraform-provider-alicloud/issues/9870))
- resource/alicloud_ecs_launch_template: Add customizeDiff to propagate the update event of latest_version_number and fix template_tags update bug. ([#9871](https://github.com/aliyun/terraform-provider-alicloud/issues/9871))
- resource/alicloud_alidns_record: Added retry strategy for DescribeDomainRecordInfo. ([#9873](https://github.com/aliyun/terraform-provider-alicloud/issues/9873))
- resource/alicloud_rds_custom_disk: Added the field bursting_enabled, delete_with_instance, instance_id, resource_group_id, tags; Removed the ForceNew for field performance_level. ([#9879](https://github.com/aliyun/terraform-provider-alicloud/issues/9879))
- resource/alicloud_wafv3_defense_rule: Added the field gmt_modified; data-source/alicloud_wafv3_domains: Added the field domain_id. ([#9883](https://github.com/aliyun/terraform-provider-alicloud/issues/9883))
- data-source/alicloud_ess_notifications: support time_zone and message_encoding. ([#9844](https://github.com/aliyun/terraform-provider-alicloud/issues/9844))
- docs: alicloud_cr_ee_instance document Economy instance_type and DISABLE image_scanner. ([#9858](https://github.com/aliyun/terraform-provider-alicloud/issues/9858))
- docs: Improved the document esa_cache_reserve_instance. ([#9885](https://github.com/aliyun/terraform-provider-alicloud/issues/9885))

BUG FIXES:

- resource/alicloud_rds_instance_cross_backup_policy: fix delete with proper parameters and pre-checks. ([#9838](https://github.com/aliyun/terraform-provider-alicloud/issues/9838))
- resource/alicloud_alikafka_instance: Fixed the update error caused by field serverless_config; Added the field vpc_sasl_domain_endpoint . ([#9855](https://github.com/aliyun/terraform-provider-alicloud/issues/9855))
- resource/alicloud_rds_custom: Fixed the diff error caused by field system_disk.category. ([#9875](https://github.com/aliyun/terraform-provider-alicloud/issues/9875))
- resource/alicloud_ros_stack_instances: Fixed duplicate entries regionids. ([#9892](https://github.com/aliyun/terraform-provider-alicloud/issues/9892))
- resource/alicloud_esa_routine_route: Fixed the int overflow bug in field config_id; Changed the field route_enable, route_name, rule from Optional to Required; Improved alicloud_esa_routine_route testcase. ([#9893](https://github.com/aliyun/terraform-provider-alicloud/issues/9893))
- testcase: fix alicloud_rds_instance_cross_backup_policy test. ([#9857](https://github.com/aliyun/terraform-provider-alicloud/issues/9857))
- docs: fix broken DescribeInstance link in alicloud_wafv3_address_book{,s}. ([#9880](https://github.com/aliyun/terraform-provider-alicloud/issues/9880))
- docs: fix Available since version for auto_asset_protection in alicloud_cloud_firewall_instance. ([#9894](https://github.com/aliyun/terraform-provider-alicloud/issues/9894))

## 1.282.0 (June 15, 2026)

- **New Data Source:** `alicloud_esa_cache_reserve_instances` ([#9841](https://github.com/aliyun/terraform-provider-alicloud/issues/9841))

ENHANCEMENTS:

- resource/alicloud_db_instance: Optimized the field sql_collector_config_value to support all engines. ([#9724](https://github.com/aliyun/terraform-provider-alicloud/issues/9724))
- resource/alicloud_ess_scaling_configuration: add resource_pool_options_strategy,resource_pool_options_private_pool_ids and resource_pool_options_private_pool_tags. ([#9799](https://github.com/aliyun/terraform-provider-alicloud/issues/9799))
- resource/alicloud_db_instance: Add UsedTime/Period for UpgradeDBInstanceMajorVersion on Prepaid instances. ([#9816](https://github.com/aliyun/terraform-provider-alicloud/issues/9816))
- resource/alicloud_cs_managed_kubernetes: support new cluster_spec values ack.pro.xlarge, ack.pro.2xlarge, ack.pro.4xlarge; data-source/alicloud_cs_clusters: docs update for new cluster_spec values. ([#9825](https://github.com/aliyun/terraform-provider-alicloud/issues/9825))
- resource/alicloud_express_connect_virtual_border_router: Refactored the resource alicloud_express_connect_virtual_border_router, document. ([#9827](https://github.com/aliyun/terraform-provider-alicloud/issues/9827))
- resource/alicloud_vpc_ipam_ipam_pool_cidr: Add retry for delete. ([#9829](https://github.com/aliyun/terraform-provider-alicloud/issues/9829))
- resource/alicloud_ros_stack: read template_body from stack and improve state polling. ([#9830](https://github.com/aliyun/terraform-provider-alicloud/issues/9830))
- resource/alicloud_ess_notification: add message_encoding property. ([#9831](https://github.com/aliyun/terraform-provider-alicloud/issues/9831))
- resource/alicloud_nlb_load_balancer_security_group_attachment: Add retry for resource updating status. ([#9836](https://github.com/aliyun/terraform-provider-alicloud/issues/9836))
- resource/alicloud_ddoscoo_domain_resource: Supported ssl_ciphers set to improved. ([#9839](https://github.com/aliyun/terraform-provider-alicloud/issues/9839))
- resource/alicloud_db_instance: Support force_encryption for MySQL and SQLServer. ([#9840](https://github.com/aliyun/terraform-provider-alicloud/issues/9840))
- resource/alicloud_privatelink_vpc_endpoint: support PVL cross-region; resource/alicloud_privatelink_vpc_endpoint_service: support PVL cross-region. ([#9849](https://github.com/aliyun/terraform-provider-alicloud/issues/9849))
- resource/alicloud_milvus_instance: add auto_pay. ([#9851](https://github.com/aliyun/terraform-provider-alicloud/issues/9851))
- resource/alicloud_cr_ee_instance: support Economy instance_type and DISABLE image_scanner. ([#9852](https://github.com/aliyun/terraform-provider-alicloud/issues/9852))
- testcase: Deprecated sdcdn testcase. ([#9818](https://github.com/aliyun/terraform-provider-alicloud/issues/9818))
- testcase: Improved cdn_real_time_log_delivery testcase. ([#9826](https://github.com/aliyun/terraform-provider-alicloud/issues/9826))
- docs: Rename apig to Cloud Native API Gateway. ([#9846](https://github.com/aliyun/terraform-provider-alicloud/issues/9846))

BUG FIXES:

- resource/alicloud_esa_routine_related_record: Fixed the int overflow bug in field record_id; Improved alicloud_esa_routine_related_record testcase. ([#9828](https://github.com/aliyun/terraform-provider-alicloud/issues/9828))
- resource/alicloud_bastionhost_instance: Fixed the update error caused by field renew_period. ([#9832](https://github.com/aliyun/terraform-provider-alicloud/issues/9832))
- resource/alicloud_cdn_domain_config: fix l2_oss_key plan diff by adding private_oss_ram_unauthorized to ignoreFunctionArg. ([#9833](https://github.com/aliyun/terraform-provider-alicloud/issues/9833))
- resource/alicloud_instance: Fix provisioned_iops and bursting_enabled not set bug. ([#9835](https://github.com/aliyun/terraform-provider-alicloud/issues/9835))

## 1.281.0 (June 08, 2026)

- **New Resource:** `alicloud_cms_agg_task_group` ([#9810](https://github.com/aliyun/terraform-provider-alicloud/issues/9810))

ENHANCEMENTS:

- resource/alicloud_esa_custom_scene_policy: Added the field start_time; Deprecated the field create_time; Improved alicloud_esa_custom_scene_policy testcase. ([#9770](https://github.com/aliyun/terraform-provider-alicloud/issues/9770))
- resource/alicloud_ddoscoo_domain_resource: Added the field custom_ciphers, ssl13_enabled, ssl_ciphers, ssl_protocols, tls13_custom_ciphers. ([#9807](https://github.com/aliyun/terraform-provider-alicloud/issues/9807))
- resource/alicloud_vswitch: require ipv6_cidr_block_mask when enabling enable_ipv6. ([#9813](https://github.com/aliyun/terraform-provider-alicloud/issues/9813))
- resource/alicloud_esa_client_ca_certificate: Added the field client_ca_certificate_hostnames. ([#9814](https://github.com/aliyun/terraform-provider-alicloud/issues/9814))
- resource/alicloud_nlb_load_balancer: Add refresh at the end of Update. ([#9819](https://github.com/aliyun/terraform-provider-alicloud/issues/9819))
- resource/alicloud_rds_custom_disk: Removed the ForceNew for field description, disk_name. ([#9820](https://github.com/aliyun/terraform-provider-alicloud/issues/9820))
- resource/alicloud_api_gateway_api: Add support for fc_service_config.content_type_category and fc_service_config.content_type_value. ([#9821](https://github.com/aliyun/terraform-provider-alicloud/issues/9821))
- data-source/alicloud_threat_detection_check_structures: refactor data-source/alicloud_threat_detection_check_item_configs: refactor data soruce. ([#9812](https://github.com/aliyun/terraform-provider-alicloud/issues/9812))
- docs: Improved the document redis_tair_instance. ([#9811](https://github.com/aliyun/terraform-provider-alicloud/issues/9811))

BUG FIXES:

- resource/alicloud_polardb_cluster: fix global_security_group_list not set on the first apply. ([#9817](https://github.com/aliyun/terraform-provider-alicloud/issues/9817))

## 1.280.0 (June 01, 2026)

- **New Resource:** `alicloud_api_gateway_backend_model` ([#9742](https://github.com/aliyun/terraform-provider-alicloud/issues/9742))
- **New Resource:** `alicloud_polardb_aicluster` ([#9749](https://github.com/aliyun/terraform-provider-alicloud/issues/9749))
- **New Resource:** `alicloud_api_gateway_stage_model` ([#9752](https://github.com/aliyun/terraform-provider-alicloud/issues/9752))
- **New Resource:** `alicloud_vpn_gateway_enhanced_vpn_gateway` ([#9794](https://github.com/aliyun/terraform-provider-alicloud/issues/9794))
- **New Resource:** `alicloud_amqp_open_source_permission` ([#9795](https://github.com/aliyun/terraform-provider-alicloud/issues/9795))
- **New Resource:** `alicloud_amqp_open_source_account` ([#9797](https://github.com/aliyun/terraform-provider-alicloud/issues/9797))
- **New Resource:** `alicloud_cms_addon_release` ([#9798](https://github.com/aliyun/terraform-provider-alicloud/issues/9798))
- **New Resource:** `alicloud_vpc_ipv6_cidr_block` ([#9801](https://github.com/aliyun/terraform-provider-alicloud/issues/9801))
- **New Data Source:** `alicloud_vpn_gateway_enhanced_vpn_gateways` ([#9794](https://github.com/aliyun/terraform-provider-alicloud/issues/9794))
- **New Data Source:** `alicloud_amqp_open_source_permissions` ([#9795](https://github.com/aliyun/terraform-provider-alicloud/issues/9795))
- **New Data Source:** `alicloud_amqp_open_source_accounts` ([#9797](https://github.com/aliyun/terraform-provider-alicloud/issues/9797))
- **New Data Source:** `alicloud_vpc_ipv6_cidr_blocks` ([#9801](https://github.com/aliyun/terraform-provider-alicloud/issues/9801))

ENHANCEMENTS:

- resource/alicloud_api_gateway_api: remove stage_names restriction to support custom stages. ([#9753](https://github.com/aliyun/terraform-provider-alicloud/issues/9753))
- resource/alicloud_cloud_firewall_vpc_firewall_ips_config: Add member_uid for get operation. ([#9755](https://github.com/aliyun/terraform-provider-alicloud/issues/9755))
- resource/alicloud_direct_mail_mail_address: Removed the account_name, password enums limitation. ([#9757](https://github.com/aliyun/terraform-provider-alicloud/issues/9757))
- resource/alicloud_vswitch: support IPv6 attributes; data-source/alicloud_vswitches: add enable_ipv6. ([#9802](https://github.com/aliyun/terraform-provider-alicloud/issues/9802))
- resource/alicloud_vpc: update IPv6 attribute schema. ([#9803](https://github.com/aliyun/terraform-provider-alicloud/issues/9803))
- docs: Improved the document privatelink_vpc_endpoint, privatelink_vpc_endpoint_service_resource. ([#9804](https://github.com/aliyun/terraform-provider-alicloud/issues/9804))

BUG FIXES:

- resource/alicloud_vswitch: fix ipv6_cidr_block_mask sending Ipv6CidrBlock=0 on removal. ([#9806](https://github.com/aliyun/terraform-provider-alicloud/issues/9806))
- testcase: fix CloudStorageGateway GatewayCacheDisk regression. ([#9765](https://github.com/aliyun/terraform-provider-alicloud/issues/9765))

## 1.279.0 (May 22, 2026)

- **New Resource:** `alicloud_ros_stack_instances` ([#9684](https://github.com/aliyun/terraform-provider-alicloud/issues/9684))
- **New Resource:** `alicloud_polardb_application` ([#9691](https://github.com/aliyun/terraform-provider-alicloud/issues/9691))
- **New Resource:** `alicloud_polardb_application_endpoint` ([#9691](https://github.com/aliyun/terraform-provider-alicloud/issues/9691))
- **New Resource:** `alicloud_polardb_batch_task` ([#9691](https://github.com/aliyun/terraform-provider-alicloud/issues/9691))
- **New Data Source:** `alicloud_polardb_batch_task` ([#9723](https://github.com/aliyun/terraform-provider-alicloud/issues/9723))
- **New Data Source:** `alicloud_esa_https_basic_configurations` ([#9736](https://github.com/aliyun/terraform-provider-alicloud/issues/9736))
- **New Data Source:** `alicloud_esa_network_optimizations` ([#9738](https://github.com/aliyun/terraform-provider-alicloud/issues/9738))
- **New Data Source:** `alicloud_esa_origin_rules` ([#9739](https://github.com/aliyun/terraform-provider-alicloud/issues/9739))

ENHANCEMENTS:

- resource/alicloud_ess_server_group_attachment: support GWLB. ([#9707](https://github.com/aliyun/terraform-provider-alicloud/issues/9707))
- resource/alicloud_ess_scaling_configuration: internet_charge_type default value remove. ([#9708](https://github.com/aliyun/terraform-provider-alicloud/issues/9708))
- resource/alicloud_cs_kubernetes_node_pools: Allow AliyunLinux4 images as image_type on k8s nodepools. ([#9711](https://github.com/aliyun/terraform-provider-alicloud/issues/9711))
- resource/alicloud_db_instance: Add force_encryption read support for SQLServer DB instance. ([#9725](https://github.com/aliyun/terraform-provider-alicloud/issues/9725))
- resource/alicloud_api_gateway_vpc_access: Add vpc_access_id. ([#9726](https://github.com/aliyun/terraform-provider-alicloud/issues/9726))
- resource/alicloud_vpc_ipv6_address: Added retry strategy for error code IncorrectStatus.Ipv6Instance. ([#9740](https://github.com/aliyun/terraform-provider-alicloud/issues/9740))
- resource/alicloud_esa_origin_pool: Changed the field origin_pool_id, origins.origin_id from TypeInt to TypeString; Improved alicloud_esa_origin_pool testcase. ([#9741](https://github.com/aliyun/terraform-provider-alicloud/issues/9741))
- resource/alicloud_esa_load_balancer: Changed the field fallback_pool, load_balancer_id, default_pools.elem from TypeInt to TypeString. ([#9743](https://github.com/aliyun/terraform-provider-alicloud/issues/9743))
- resource/alicloud_cs_kubernetes_node_pool: add image_type AliyunLinux4ContainerOptimizedArm64. ([#9745](https://github.com/aliyun/terraform-provider-alicloud/issues/9745))
- resource/alicloud_cen_transit_router_vpc_attachment: add options support; data-source/alicloud_cen_transit_router_vpc_attachments: add options output. ([#9746](https://github.com/aliyun/terraform-provider-alicloud/issues/9746))
- resource/alicloud_rds_custom: update generated implementation and tests. ([#9747](https://github.com/aliyun/terraform-provider-alicloud/issues/9747))
- docs: Fixed resource alicloud_vswitch document error. ([#9722](https://github.com/aliyun/terraform-provider-alicloud/issues/9722))
- docs: fix version note from v1.117.0 to v1.5.1. ([#9727](https://github.com/aliyun/terraform-provider-alicloud/issues/9727))
- docs: type support GWLB. ([#9750](https://github.com/aliyun/terraform-provider-alicloud/issues/9750))
- deprecate: mark all DBFS resources and data sources as deprecated. ([#9732](https://github.com/aliyun/terraform-provider-alicloud/issues/9732))

BUG FIXES:

- resource/alicloud_api_gateway_api: Fix backend_id read issue. ([#9726](https://github.com/aliyun/terraform-provider-alicloud/issues/9726))
- resource/alicloud_redis_tair_instance: Fixed the bug of security_ips perpetual diff. ([#9730](https://github.com/aliyun/terraform-provider-alicloud/issues/9730))
- resource/alicloud_elasticsearch_instance: Fixed the action SetRenewal invalid error when using an international account. ([#9731](https://github.com/aliyun/terraform-provider-alicloud/issues/9731))
- resource/alicloud_vpc_ipam_ipam_pool: fix error code checks; resource/alicloud_vpc_ipam_ipam_pool_cidr: fix error code checks. ([#9744](https://github.com/aliyun/terraform-provider-alicloud/issues/9744))
- resource/alicloud_slb_listener: Fixed the import error caused by field health_check_type. ([#9748](https://github.com/aliyun/terraform-provider-alicloud/issues/9748))

## 1.278.0 (May 09, 2026)

- **New Resource:** `alicloud_api_gateway_group_plugin_attachment` ([#9714](https://github.com/aliyun/terraform-provider-alicloud/issues/9714))
- **New Resource:** `alicloud_oss_bucket_object_worm_configuration` ([#9716](https://github.com/aliyun/terraform-provider-alicloud/issues/9716))
- **New Resource:** `alicloud_cms_prometheus_view` ([#9718](https://github.com/aliyun/terraform-provider-alicloud/issues/9718))
- **New Resource:** `alicloud_ecs_disk_default_kms_key` ([#9720](https://github.com/aliyun/terraform-provider-alicloud/issues/9720))

ENHANCEMENTS:

- provider: default OSS SDK client to v4 signature. ([#9721](https://github.com/aliyun/terraform-provider-alicloud/issues/9721))
- resource/alicloud_oss_bucket_replication: Remove the maximum items validation for prefix_set. ([#9609](https://github.com/aliyun/terraform-provider-alicloud/issues/9609))
- resource/alicloud_cloud_firewall_vpc_cen_tr_firewall: Change firewall_subnet_cidr, tr_attachment_master_cidr, tr_attachmen_slave_cide from required to optional. ([#9699](https://github.com/aliyun/terraform-provider-alicloud/issues/9699))
- resource/alicloud_ecs_disk: Added retry strategy for error code LastTokenProcessing. ([#9700](https://github.com/aliyun/terraform-provider-alicloud/issues/9700))
- resource/alicloud_cs_kubernetes: support nftables proxy_mode; resource/alicloud_cs_managed_kubernetes: support nftables proxy_mode. ([#9705](https://github.com/aliyun/terraform-provider-alicloud/issues/9705))
- resource/alicloud_gpdb_instance: Add more supported instance_pec. ([#9709](https://github.com/aliyun/terraform-provider-alicloud/issues/9709))
- resource/alicloud_esa_cache_rule: Removed the additional_cacheable_ports enums limitation. ([#9713](https://github.com/aliyun/terraform-provider-alicloud/issues/9713))
- resource/alicloud_cms_prometheus_instance: Added retry strategy for error code 400. ([#9715](https://github.com/aliyun/terraform-provider-alicloud/issues/9715))
- resource/alicloud_oss_bucket_object: support object_worm_mode, object_worm_retain_until_date. resource/alicloud_oss_bucket_object_worm_configuration: mark rule as Optional+Computed. ([#9717](https://github.com/aliyun/terraform-provider-alicloud/issues/9717))
- improvement: sync resource/data source deprecation notice from docs to code. ([#9706](https://github.com/aliyun/terraform-provider-alicloud/issues/9706))
- docs: update alicloud_instance attribute network_interfaces. ([#9696](https://github.com/aliyun/terraform-provider-alicloud/issues/9696))
- docs: product eais has been offline, mark resources as deprecated. ([#9702](https://github.com/aliyun/terraform-provider-alicloud/issues/9702))
- docs: update alicloud_cr_ee_instance doc for international site. ([#9703](https://github.com/aliyun/terraform-provider-alicloud/issues/9703))
- docs: update cr ee doc for international site. ([#9704](https://github.com/aliyun/terraform-provider-alicloud/issues/9704))

BUG FIXES:

- testcase: fix oos testcase. ([#9688](https://github.com/aliyun/terraform-provider-alicloud/issues/9688))

## 1.277.0 (April 27, 2026)

- **New Resource:** `alicloud_alidns_cloud_gtm_address` ([#9645](https://github.com/aliyun/terraform-provider-alicloud/issues/9645))
- **New Resource:** `alicloud_alidns_cloud_gtm_address_pool` ([#9664](https://github.com/aliyun/terraform-provider-alicloud/issues/9664))
- **New Resource:** `alicloud_ecs_disk_encryption_by_default` ([#9670](https://github.com/aliyun/terraform-provider-alicloud/issues/9670))
- **New Resource:** `alicloud_cms_integration_policy` ([#9676](https://github.com/aliyun/terraform-provider-alicloud/issues/9676))
- **New Resource:** `alicloud_alidns_cloud_gtm_instance_config` ([#9680](https://github.com/aliyun/terraform-provider-alicloud/issues/9680))
- **New Resource:** `alicloud_alidns_cloud_gtm_monitor_template` ([#9690](https://github.com/aliyun/terraform-provider-alicloud/issues/9690))
- **New Resource:** `alicloud_cms_prometheus_instance` ([#9694](https://github.com/aliyun/terraform-provider-alicloud/issues/9694))

ENHANCEMENTS:

- resource/alicloud_db_instance: Added the field collect_stat_mode, time_zone, collation, force_encryption, ssl_certificate, ssl_password, tde_certificate, tde_private_key, tde_password, tde_db_name. ([#9628](https://github.com/aliyun/terraform-provider-alicloud/issues/9628))
- resource/alicloud_pai_workspace_workspace: Added the field resource_group_id; Improved alicloud_pai_workspace_workspace testcase. ([#9667](https://github.com/aliyun/terraform-provider-alicloud/issues/9667))
- resource/alicloud_log_project: Support v4 sign; resource/alicloud_log_machine_group: add testcase to verify if v4 sign is correct. ([#9671](https://github.com/aliyun/terraform-provider-alicloud/issues/9671))
- resource/alicloud_security_group_rule: Remove the cidr_ip and ipv6_cidr_ip constraint. ([#9673](https://github.com/aliyun/terraform-provider-alicloud/issues/9673))
- resource/alicloud_kms_instance: Added the field deletion_protection. ([#9687](https://github.com/aliyun/terraform-provider-alicloud/issues/9687))
- resource/alicloud_alb_listener: update idle_time and request_timeout range to 0~600. ([#9689](https://github.com/aliyun/terraform-provider-alicloud/issues/9689))
- resource/alicloud_eflo_node: reset payment_type default to Subscription and fixes the extending error when happening the internal throlling error. ([#9693](https://github.com/aliyun/terraform-provider-alicloud/issues/9693))

BUG FIXES:

- testcase: fix regression test cases for vpc. ([#9692](https://github.com/aliyun/terraform-provider-alicloud/issues/9692))

## 1.276.0 (April 17, 2026)

- **New Resource:** `alicloud_cloud_firewall_nat_firewall_control_policy_order` ([#9649](https://github.com/aliyun/terraform-provider-alicloud/issues/9649))
- **New Resource:** `alicloud_cloud_firewall_vpc_firewall_control_policy_order` ([#9650](https://github.com/aliyun/terraform-provider-alicloud/issues/9650))
- **New Resource:** `alicloud_cms_workspace` ([#9658](https://github.com/aliyun/terraform-provider-alicloud/issues/9658))
- **New Resource:** `alicloud_esa_custom_response_code_rule` ([#9659](https://github.com/aliyun/terraform-provider-alicloud/issues/9659))

ENHANCEMENTS:

- resource/alicloud_cs_managed_kubernetes: support modify encryption_provider_key. ([#9606](https://github.com/aliyun/terraform-provider-alicloud/issues/9606))
- resource/alicloud_ots_instance: upgrade ListClusterType API. ([#9613](https://github.com/aliyun/terraform-provider-alicloud/issues/9613))
- resource/alicloud_cen_traffic_marking_policy: Refactored the resource alicloud_cen_traffic_marking_policy; Improved alicloud_cen_traffic_marking_policy testcase. ([#9626](https://github.com/aliyun/terraform-provider-alicloud/issues/9626))
- resource/alicloud_cen_transit_router_cidr: Marked publish_cidr_route as Computed; resource/alicloud_cen_transit_router_ecr_attachment: Support new attribute order_type; resource/alicloud_cen_transit_router_grant_attachment: Optimized docs; resource/alicloud_cen_transit_router_vbr_attachment: add retry codes; resource/alicloud_cen_transit_router_vpc_attachment: Support new attribute order_type; resource/alicloud_cen_transit_router_vpn_attachment: Support new attribute order_type. ([#9627](https://github.com/aliyun/terraform-provider-alicloud/issues/9627))
- resource/alicloud_esa_site: Added the field automatic_frequency_control_action_type, automatic_frequency_control_enable, automatic_frequency_control_level, performance_data_collection_enable, real_client_ip_header_name, site_waf_settings. ([#9640](https://github.com/aliyun/terraform-provider-alicloud/issues/9640))
- resource/alicloud_ocean_base_instance: update validation. ([#9642](https://github.com/aliyun/terraform-provider-alicloud/issues/9642))
- resource/alicloud_lindorm_instance: update validation. ([#9643](https://github.com/aliyun/terraform-provider-alicloud/issues/9643))
- resource/alicloud_instance: Removed the ForceNew for field role_name. ([#9646](https://github.com/aliyun/terraform-provider-alicloud/issues/9646))
- resouce/alicloud_cloud_firewall_vpc_firewall_control_policy: change new_order to optional. ([#9649](https://github.com/aliyun/terraform-provider-alicloud/issues/9649))
- resource/alicloud_cloud_firewall_vpc_firewall_control_policy: Change order to optional and support for update. ([#9650](https://github.com/aliyun/terraform-provider-alicloud/issues/9650))
- resource/alicloud_cr_namespace: deprecated resource/alicloud_cr_repo: deprecated datasource/alicloud_cr_namespaces: deprecated datasource/alicloud_cr_repos: deprecated. ([#9652](https://github.com/aliyun/terraform-provider-alicloud/issues/9652))
- resource/alicloud_cs_application: removed resource/alicloud_cs_swarm: removed resource/alicloud_cs_kubernetes_autoscaler: deprecated resource/alicloud_cs_kubernetes: deprecated resource/alicloud_cs_edge_kubernetes: deprecated resource/alicloud_cs_serverless_kubernetes: deprecated. ([#9653](https://github.com/aliyun/terraform-provider-alicloud/issues/9653))
- data-source/alicloud_cs_kubernetes_clusters: deprecated data-source/alicloud_cs_managed_kubernetes_clusters:deprecated data-source/alicloud_cs_edge_kubernetes_clusters:deprecated data-source/alicloud_cs_serverless_kubernetes_clusters:deprecated. ([#9656](https://github.com/aliyun/terraform-provider-alicloud/issues/9656))
- docs: Update ssl_certificates_service_pca_certificate document. ([#9424](https://github.com/aliyun/terraform-provider-alicloud/issues/9424))
- docs: Update available version. ([#9651](https://github.com/aliyun/terraform-provider-alicloud/issues/9651))

BUG FIXES:

- resource/alicloud_rocketmq_instance: Fix send_receive_ratio validation issue for rocketmq_instance. ([#9407](https://github.com/aliyun/terraform-provider-alicloud/issues/9407))
- resource/alicloud_cs_kubernetes_node_pool: Fix user_data and pre_user_data cannot be cleared; resource/alicloud_ecs_key_pair: Adjust the timeout duration of the delete operation. ([#9608](https://github.com/aliyun/terraform-provider-alicloud/issues/9608))
- resource/alicloud_vpc: Fix bug that CIDR in secondary_cidr_blocks will be removed then reattach. ([#9629](https://github.com/aliyun/terraform-provider-alicloud/issues/9629))
- resource/alicloud_cs_kubernetes_addon: fix get next_version; data-source/alicloud_cs_kubernetes_addons: fix get next_version. ([#9648](https://github.com/aliyun/terraform-provider-alicloud/issues/9648))
- testcase: Fixed TestAccAliCloudRocketmqInstance_SendReceiveRatioValidation testcase. ([#9661](https://github.com/aliyun/terraform-provider-alicloud/issues/9661))

## 1.275.0 (April 10, 2026)

- **New Resource:** `alicloud_rds_custom_disk_attachment` ([#9621](https://github.com/aliyun/terraform-provider-alicloud/issues/9621))

ENHANCEMENTS:

- resource/alicloud_vpn_gateway_vpn_attachment: Support new attribute tunnel_options_specification.role. ([#9615](https://github.com/aliyun/terraform-provider-alicloud/issues/9615))
- resource/alicloud_instance: Added the field spot_interruption_behavior; Deprecated the field role_name. ([#9616](https://github.com/aliyun/terraform-provider-alicloud/issues/9616))
- resource/alicloud_security_group_rule: Add cidr constraint for cidr_ip and ipv6_cidr_ip. ([#9617](https://github.com/aliyun/terraform-provider-alicloud/issues/9617))

BUG FIXES:

- resource/alicloud_rds_custom: Fixed the diff error caused by field data_disk. ([#9622](https://github.com/aliyun/terraform-provider-alicloud/issues/9622))

## 1.274.0 (April 03, 2026)

- **New Data Source:** `alicloud_esa_waf_rulesets` ([#9597](https://github.com/aliyun/terraform-provider-alicloud/issues/9597))

ENHANCEMENTS:

- resource/alicloud_nlb_server_group: support health_check_http_version. ([#9542](https://github.com/aliyun/terraform-provider-alicloud/issues/9542))
- resource/alicloud_vpc_nat_ip: Refactored the resource alicloud_vpc_nat_ip; Removed the field nat_ip_cidr_id; Added retry strategy for error code IncorrectStatus.NatGateway. ([#9564](https://github.com/aliyun/terraform-provider-alicloud/issues/9564))
- resource/alicloud_adb_lake_account: Added the field ram_user_list; Improved alicloud_adb_lake_account testcase. ([#9578](https://github.com/aliyun/terraform-provider-alicloud/issues/9578))
- resource/alicloud_resource_manager_resource_share: Added the field resource_properties. ([#9580](https://github.com/aliyun/terraform-provider-alicloud/issues/9580))
- resource/alicloud_resource_manager_shared_resource: Added the field properties_resource_arn, resource_property. ([#9586](https://github.com/aliyun/terraform-provider-alicloud/issues/9586))
- resource/alicloud_instance: Supported data_disks.category set to cloud_regional_disk_auto, elastic_ephemeral_disk_standard, elastic_ephemeral_disk_premium. ([#9588](https://github.com/aliyun/terraform-provider-alicloud/issues/9588))
- resource/alicloud_esa_cache_rule: Added the field post_body_cache_key, post_body_size_limit, post_cache. ([#9590](https://github.com/aliyun/terraform-provider-alicloud/issues/9590))
- resource/alicloud_forward_entry: Refactored the resource alicloud_forward_entry; Added retry strategy for error code OperationUnsupported.EipInBinding, IncorrectStatus, TaskConflict, IncorretForwardEntryStatus, IncorrectStatus.NATGW. ([#9592](https://github.com/aliyun/terraform-provider-alicloud/issues/9592))
- resource/alicloud_security_group_rule: refactor code and tests. ([#9593](https://github.com/aliyun/terraform-provider-alicloud/issues/9593))
- resource/alicloud_cs_kubernetes_policy_instance: parameter action set to Computed. ([#9595](https://github.com/aliyun/terraform-provider-alicloud/issues/9595))
- resource/alicloud_alikafka_instance: Added retry strategy for error code BIZ_INSTANCE_UPDATE_AUTO_CREATE_TOPIC_STATUS_ERROR. ([#9596](https://github.com/aliyun/terraform-provider-alicloud/issues/9596))
- resource/alicloud_esa_rate_plan_instance: Refactored the resource alicloud_esa_rate_plan_instance; Improved alicloud_esa_rate_plan_instance testcase. ([#9599](https://github.com/aliyun/terraform-provider-alicloud/issues/9599))
- resource/alicloud_amqp_instance: Added the field vpc_id, vswitch_ids, security_group_id, listener_mode. ([#9607](https://github.com/aliyun/terraform-provider-alicloud/issues/9607))
- data-source/alicloud_nlb_server_groups: support health_check_http_version. ([#9542](https://github.com/aliyun/terraform-provider-alicloud/issues/9542))
- doc: update the alicloud provider docs to indicate it already supports 25.3. ([#9280](https://github.com/aliyun/terraform-provider-alicloud/issues/9280))
- docs: alicloud_nlb_server_group document update. ([#9579](https://github.com/aliyun/terraform-provider-alicloud/issues/9579))
- docs: Improved the document vpc_route_entry. ([#9600](https://github.com/aliyun/terraform-provider-alicloud/issues/9600))
- docs: Update network_acl document. ([#9610](https://github.com/aliyun/terraform-provider-alicloud/issues/9610))

BUG FIXES:

- resource/alicloud_ecs_key_pair_attachment: Fixed the import error. ([#9589](https://github.com/aliyun/terraform-provider-alicloud/issues/9589))
- resource/alicloud_cloud_firewall_instance: Fix v1 instance issues update test case. ([#9591](https://github.com/aliyun/terraform-provider-alicloud/issues/9591))
- data-source/alicloud_cs_kubernetes_addons: fix get next_version, add supported_actions attribute. ([#9605](https://github.com/aliyun/terraform-provider-alicloud/issues/9605))

## 1.273.0 (March 13, 2026)

- **New Resource:** `alicloud_nlb_hd_monitor_region_config` ([#9545](https://github.com/aliyun/terraform-provider-alicloud/issues/9545))
- **New Resource:** `alicloud_simple_application_server_disk` ([#9553](https://github.com/aliyun/terraform-provider-alicloud/issues/9553))
- **New Resource:** `alicloud_sls_logtail_pipeline_config` ([#9567](https://github.com/aliyun/terraform-provider-alicloud/issues/9567))

ENHANCEMENTS:

- provider: Supported new region cn-zhongwei. ([#9571](https://github.com/aliyun/terraform-provider-alicloud/issues/9571))
- resource/alicloud_polardb_cluster: add enable_dynamodb compatibility. ([#9531](https://github.com/aliyun/terraform-provider-alicloud/issues/9531))
- resource/alicloud_dms_enterprise_instance: Update legacy to latest API. ([#9538](https://github.com/aliyun/terraform-provider-alicloud/issues/9538))
- resource/alicloud_rds_backup: Added the field backup_retention_period. ([#9546](https://github.com/aliyun/terraform-provider-alicloud/issues/9546))
- resource/alicloud_vpc_nat_ip_cidr: Refactored the resource alicloud_vpc_nat_ip_cidr; Added the field create_time. ([#9547](https://github.com/aliyun/terraform-provider-alicloud/issues/9547))
- resource/alicloud_ecs_network_interface: Added the field delete_on_release. ([#9548](https://github.com/aliyun/terraform-provider-alicloud/issues/9548))
- resource/alicloud_redis_tair_instance: Added the field tde_status, encryption_name, encryption_key, role_arn. ([#9552](https://github.com/aliyun/terraform-provider-alicloud/issues/9552))
- resource/alicloud_adb_account: Refactored the resource alicloud_adb_account; Added the field account_type, tags, status. ([#9557](https://github.com/aliyun/terraform-provider-alicloud/issues/9557))
- resource/alicloud_rds_clone_db_instance: CloneDbInstance Support Tags. ([#9558](https://github.com/aliyun/terraform-provider-alicloud/issues/9558))
- resource/alicloud_hbr_policy_binding: Added the field oss_detail, ignore_archive_object, inventory_cleanup_policy, inventory_id. ([#9559](https://github.com/aliyun/terraform-provider-alicloud/issues/9559))
- resource/alicloud_cs_kubernetes_addon: marks next_version and can_upgrade attributes as deprecated, fix potential panic when updating addon; improve tests. ([#9569](https://github.com/aliyun/terraform-provider-alicloud/issues/9569))
- resource/alicloud_esa_*: Add retry codes. ([#9572](https://github.com/aliyun/terraform-provider-alicloud/issues/9572))
- resource/alicloud_redis_tair_instance: Add retry code and improved testcase and document. ([#9573](https://github.com/aliyun/terraform-provider-alicloud/issues/9573))
- resource/alicloud_esa_*: Add retry codes. ([#9574](https://github.com/aliyun/terraform-provider-alicloud/issues/9574))
- data-source/alicloud_ram_groups: Handle 404 error. ([#9544](https://github.com/aliyun/terraform-provider-alicloud/issues/9544))
- testcase: Improves unit tests. ([#9560](https://github.com/aliyun/terraform-provider-alicloud/issues/9560))
- testcase: Improves test for common utils. ([#9561](https://github.com/aliyun/terraform-provider-alicloud/issues/9561))
- testcase: Improves test for common utils. ([#9562](https://github.com/aliyun/terraform-provider-alicloud/issues/9562))
- docs: fix payment_type valid values documentation for elasticsearch_instance. ([#9549](https://github.com/aliyun/terraform-provider-alicloud/issues/9549))
- docs: Update oss_bucket, oss_bucket_cors, oss_bucket_policy, oss_bucket_referer documents. ([#9550](https://github.com/aliyun/terraform-provider-alicloud/issues/9550))
- docs: Update pvtz_service document. ([#9551](https://github.com/aliyun/terraform-provider-alicloud/issues/9551))
- docs: Update SKILL document. ([#9555](https://github.com/aliyun/terraform-provider-alicloud/issues/9555))
- docs: update ess_scaling_configuration document. ([#9563](https://github.com/aliyun/terraform-provider-alicloud/issues/9563))

BUG FIXES:

- resource/alicloud_dms_enterprise_instance: Fix create always trigger update bug. ([#9537](https://github.com/aliyun/terraform-provider-alicloud/issues/9537))
- resource/alicloud_config_aggregator: Fix the number parsing overflow issue. ([#9543](https://github.com/aliyun/terraform-provider-alicloud/issues/9543))
- data-source/alicloud_db_instance_classes: Fixed instance_charge_type invalid error. ([#9570](https://github.com/aliyun/terraform-provider-alicloud/issues/9570))

## 1.272.1 (March 2, 2026)

ENHANCEMENTS:
- resource/alicloud_esa_site: Added the field ai_mode, ai_template, global_mode. ([#9539](https://github.com/aliyun/terraform-provider-alicloud/issues/9539))
- resource/alicloud_elasticsearch_instance: Added the field kibana_private_domain. ([#9540](https://github.com/aliyun/terraform-provider-alicloud/issues/9540))

## 1.272.0 (March 2, 2026)

- **New Resource:** `alicloud_live_domain` ([#9513](https://github.com/aliyun/terraform-provider-alicloud/issues/9513))

ENHANCEMENTS:

- resource/alicloud_oos_patch_baseline: Support Fedora, Suse, RockyLinux for operation_system. ([#9515](https://github.com/aliyun/terraform-provider-alicloud/issues/9515))
- resource/alicloud_vpc_ipam_ipam: Added the field public_default_scope_id. ([#9518](https://github.com/aliyun/terraform-provider-alicloud/issues/9518))
- resource/alicloud_vpc_ipam_ipam_pool: Added the field ipv6_isp. ([#9519](https://github.com/aliyun/terraform-provider-alicloud/issues/9519))
- resource/alicloud_adb_db_cluster_lake_version: Removed the ForceNew for field payment_type; Supported for new action ModifyDBClusterPayType. ([#9520](https://github.com/aliyun/terraform-provider-alicloud/issues/9520))
- resource/alicloud_vpc_ipam_ipam_pool: marked ipv6_isp as Computed; resource/alicloud_vpc_ipam_ipam_pool_cidr: add new attribute netmask_length. ([#9524](https://github.com/aliyun/terraform-provider-alicloud/issues/9524))
- resource/alicloud_api_gateway_vpc_access: sort import, resource/alicloud_resource_manager_account: fix cannot update issue. ([#9526](https://github.com/aliyun/terraform-provider-alicloud/issues/9526))
- resource/alicloud_elasticsearch_instance: Fixed bug while creating enable_kibana_public_network with false. ([#9528](https://github.com/aliyun/terraform-provider-alicloud/issues/9528))
- resource/alicloud_resource_manager_account: Fixed the update error. ([#9534](https://github.com/aliyun/terraform-provider-alicloud/issues/9534))
- docs: Update max_compute_tenant_role_user_attachment document. ([#9532](https://github.com/aliyun/terraform-provider-alicloud/issues/9532))
- docs: Update ehpc_cluster document. ([#9533](https://github.com/aliyun/terraform-provider-alicloud/issues/9533))
- docs: Deprecated fc old version. ([#9536](https://github.com/aliyun/terraform-provider-alicloud/issues/9536))

BUG FIXES:

- resource/alicloud_ess_scaling_configuration: Fix when instance_type instance_types and instance_type_override do not set, only set instance_pattern_info exception. ([#9516](https://github.com/aliyun/terraform-provider-alicloud/issues/9516))
- resource/alicloud_resource_manager_account: Fixed the update error caused by field payer_account_id; Improved alicloud_resource_manager_account testcase. ([#9517](https://github.com/aliyun/terraform-provider-alicloud/issues/9517))
- resource/alicloud_db_instance: Fix parameter.max_connections is cannot update bug. ([#9529](https://github.com/aliyun/terraform-provider-alicloud/issues/9529))
- testcase: fix sweeper for vpc. ([#9530](https://github.com/aliyun/terraform-provider-alicloud/issues/9530))

## 1.271.0 (February 11, 2026)

- **New Resource:** `alicloud_ddoscoo_domain_precise_access_rule` ([#9489](https://github.com/aliyun/terraform-provider-alicloud/issues/9489))
- **New Resource:** `alicloud_ddoscoo_web_cc_rule` ([#9490](https://github.com/aliyun/terraform-provider-alicloud/issues/9490))
- **New Resource:** `alicloud_cloud_firewall_user_alarm_config` ([#9494](https://github.com/aliyun/terraform-provider-alicloud/issues/9494))
- **New Resource:** `alicloud_oss_bucket_archive_direct_read` ([#9501](https://github.com/aliyun/terraform-provider-alicloud/issues/9501))
- **New Resource:** `alicloud_oss_bucket_response_header` ([#9502](https://github.com/aliyun/terraform-provider-alicloud/issues/9502))
- **New Resource:** `alicloud_oss_bucket_overwrite_config` ([#9506](https://github.com/aliyun/terraform-provider-alicloud/issues/9506))

ENHANCEMENTS:

- resource/alicloud_click_house_enterprise_db_cluster_computing_group: Added the field computing_group_endpoint_names, computing_group_endpoints, computing_group_public_endpoints, computing_group_status. ([#9448](https://github.com/aliyun/terraform-provider-alicloud/issues/9448))
- resource/alicloud_polardb_cluster: support global_security_group_list; fix creation_option RecoverFromRecyclebin; fix lower_case_table_names behavior when not manually set; optimize document. ([#9470](https://github.com/aliyun/terraform-provider-alicloud/issues/9470))
- resource/alicloud_mongodb_instance: Added the field auto_renew_duration, src_db_instance_id, restore_time, force_encryption, key_ids, zone_infos. ([#9475](https://github.com/aliyun/terraform-provider-alicloud/issues/9475))
- resource/alicloud_threat_detection_baseline_strategy: Custom 404 error and update test case. ([#9477](https://github.com/aliyun/terraform-provider-alicloud/issues/9477))
- resource/alicloud_mongodb_sharding_instance: Added the field auto_renew_duration, src_db_instance_id, restore_time, force_encryption, key_ids, zone_infos. ([#9481](https://github.com/aliyun/terraform-provider-alicloud/issues/9481))
- resource/alicloud_ecs_auto_snapshot_policy_attachment: Refactored the resource alicloud_ecs_auto_snapshot_policy_attachment; Added the field region_id; Added retry strategy for error code InvalidOperation.Conflict. ([#9491](https://github.com/aliyun/terraform-provider-alicloud/issues/9491))
- resource/alicloud_data_works_data_source: Optimize map value get. ([#9498](https://github.com/aliyun/terraform-provider-alicloud/issues/9498))
- resource/alicloud_cloud_firewall_vpc_cen_tr_firewall: Add support for firewall_eni_id, firewall_eni_vpc_id, tr_attachment_id. ([#9504](https://github.com/aliyun/terraform-provider-alicloud/issues/9504))
- resource/alicloud_sls_scheduled_sql: Add new attribute status. ([#9509](https://github.com/aliyun/terraform-provider-alicloud/issues/9509))
- resource/alicloud_cloud_firewall_vpc_cen_tr_firewall: Rename tr_attachment_id to firewall_vpc_attachment_id ([#9510](https://github.com/aliyun/terraform-provider-alicloud/issues/9510))
- data-source/alicloud_cr_ee_repos: Remove ForceNew. ([#9468](https://github.com/aliyun/terraform-provider-alicloud/issues/9468))
- data-source/alicloud_mongodb_instances: Added the field status, restore_ranges, enable_details; Improved alicloud_mongodb_instances testcase and document. ([#9478](https://github.com/aliyun/terraform-provider-alicloud/issues/9478))
- data-source/alicloud_images: update code, testcases and document. ([#9512](https://github.com/aliyun/terraform-provider-alicloud/issues/9512))
- docs: Update max_compute_tenant_role_user_attachment document. ([#9485](https://github.com/aliyun/terraform-provider-alicloud/issues/9485))
- docs: Improved the document mongodb_instance. ([#9487](https://github.com/aliyun/terraform-provider-alicloud/issues/9487))
- docs: Improved subcategory for Cas. ([#9492](https://github.com/aliyun/terraform-provider-alicloud/issues/9492))
- docs: Update ehpc_cluster_v2 example. ([#9496](https://github.com/aliyun/terraform-provider-alicloud/issues/9496))
- docs: Update sls_collection_policy document. ([#9507](https://github.com/aliyun/terraform-provider-alicloud/issues/9507))
- docs: Update sls_etl document. ([#9508](https://github.com/aliyun/terraform-provider-alicloud/issues/9508))

BUG FIXES:

- resource/alicloud_api_gateway_vpc_access: Fixed the read error. ([#9472](https://github.com/aliyun/terraform-provider-alicloud/issues/9472))
- resource/alicloud_auto_provisioning_group: Fix lint R006, alicloud_edas_k8s_slb_attachment Fix lint R006, alicloud_emrv2_cluster Fix lint R006, alicloud_maxcompute_project Fix lint R006 and update API wrapper, alicloud_oss_bucket Fix lint R006 alicloud_threat_detection_baseline_strategy Fix lint R006. ([#9476](https://github.com/aliyun/terraform-provider-alicloud/issues/9476))
- resource/alicloud_log_store_index: Fix lint issue and update testcases, resource/alicloud_network_acl_attachment: Optimize code and update testcases. ([#9479](https://github.com/aliyun/terraform-provider-alicloud/issues/9479))
- resource/alicloud_data_works_data_source: Fix connection_properties not set bug. ([#9488](https://github.com/aliyun/terraform-provider-alicloud/issues/9488))
- resource/alicloud_config_rule: Fixed bug while creating config rule with scope_compliance_resource_types. ([#9497](https://github.com/aliyun/terraform-provider-alicloud/issues/9497))
- resource/alicloud_cs_kubernetes_node_pool: fix upgrade params. ([#9499](https://github.com/aliyun/terraform-provider-alicloud/issues/9499))
- resource/alicloud_cs_autoscaling_config: fix read addon config error. ([#9500](https://github.com/aliyun/terraform-provider-alicloud/issues/9500))
- resource/alicloud_vpc: Fixed bug while modify secondary_cidr_blocks. ([#9505](https://github.com/aliyun/terraform-provider-alicloud/issues/9505))
- data-source/alicloud_cdn_ip_info: Fix lint AT005. ([#9471](https://github.com/aliyun/terraform-provider-alicloud/issues/9471))

## 1.270.0 (February 03, 2026)

- **New Resource:** `alicloud_cloud_monitor_service_agent_config` ([#9429](https://github.com/aliyun/terraform-provider-alicloud/issues/9429))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster_computing_group` ([#9435](https://github.com/aliyun/terraform-provider-alicloud/issues/9435))
- **New Resource:** `alicloud_ssl_certificates_service_pca_cert` ([#9453](https://github.com/aliyun/terraform-provider-alicloud/issues/9453))
- **New Resource:** `alicloud_max_compute_tenant_role_user_attachment` ([#9454](https://github.com/aliyun/terraform-provider-alicloud/issues/9454))

ENHANCEMENTS:

- client: Add computenestsupplier endpoint. ([#9432](https://github.com/aliyun/terraform-provider-alicloud/issues/9432))
- resource/alicloud_click_house_enterprise_db_cluster: Added the field description, node_count, node_scale_max, node_scale_min, resource_group_id, tags. ([#9433](https://github.com/aliyun/terraform-provider-alicloud/issues/9433))
- resource/alicloud_esa_cache_rule: Support follow_origin_override for edge_cache_mode. ([#9437](https://github.com/aliyun/terraform-provider-alicloud/issues/9437))
- resource/alicloud_fcv3_custom_domain: Added the field cors_config. ([#9447](https://github.com/aliyun/terraform-provider-alicloud/issues/9447))
- resource/alicloud_alikafka_sasl_acl: Refactored the resource alicloud_alikafka_sasl_acl; Added the field acl_permission_type, acl_operation_types. ([#9450](https://github.com/aliyun/terraform-provider-alicloud/issues/9450))
- resource/alicloud_click_house_enterprise_db_cluster: Added the field category, charge_type, computing_group_ids, endpoints. ([#9455](https://github.com/aliyun/terraform-provider-alicloud/issues/9455))
- resource/alicloud_ehpc_cluster_v2: Added the field key_pair_name. ([#9457](https://github.com/aliyun/terraform-provider-alicloud/issues/9457))
- resource/alicloud_ddoscoo_domain_resource: Added the field ai_mode, ai_template, black_list, bw_list_enable, cc_global_switch, white_list. ([#9460](https://github.com/aliyun/terraform-provider-alicloud/issues/9460))
- resource/alicloud_mongodb_audit_policy: Added the field filter. ([#9462](https://github.com/aliyun/terraform-provider-alicloud/issues/9462))
- resource/alicloud_click_house_enterprise_db_cluster_backup_policy: improved testcase and document. ([#9464](https://github.com/aliyun/terraform-provider-alicloud/issues/9464))
- resource/alicloud_esa_record: Supported auth_type set to private_cross_account. ([#9465](https://github.com/aliyun/terraform-provider-alicloud/issues/9465))
- resource/alicloud_click_house_enterprise_db_cluster: Mark scale_max and scale_min as computed. ([#9467](https://github.com/aliyun/terraform-provider-alicloud/issues/9467))
- data-source/alicloud_cr_ee_repos: Added retry strategy; Improved alicloud_cr_ee_repos testcase and document. ([#9452](https://github.com/aliyun/terraform-provider-alicloud/issues/9452))

BUG FIXES:

- resource/alicloud_fcv3_functions: fix layers not mapped to the service response. ([#9428](https://github.com/aliyun/terraform-provider-alicloud/issues/9428))
- resource/alicloud_vpc: Fixed the error of creating default vpc caused by state refresh. ([#9436](https://github.com/aliyun/terraform-provider-alicloud/issues/9436))
- resource/alicloud_log_store: fix infrequent ttl set. ([#9438](https://github.com/aliyun/terraform-provider-alicloud/issues/9438))
- resource/alicloud_cdn_domain_new: Fixed the update error caused by field scope. ([#9439](https://github.com/aliyun/terraform-provider-alicloud/issues/9439))
- resource/alicloud_elasticsearch_instance: Fixed bug while creating prepaid instance. ([#9440](https://github.com/aliyun/terraform-provider-alicloud/issues/9440))
- resource/alicloud_ssl_certificates_service_pca_certificate: Fixed the diff error caused by field crl_day. ([#9451](https://github.com/aliyun/terraform-provider-alicloud/issues/9451))

## 1.269.0 (January 26, 2026)

- **New Resource:** `alicloud_cloud_firewall_vpc_firewall_ips_config` ([#9405](https://github.com/aliyun/terraform-provider-alicloud/issues/9405))
- **New Resource:** `alicloud_cloud_firewall_instance_v2` ([#9409](https://github.com/aliyun/terraform-provider-alicloud/issues/9409))
- **New Resource:** `alicloud_cloud_firewall_vpc_firewall_acl_engine_mode` ([#9427](https://github.com/aliyun/terraform-provider-alicloud/issues/9427))
- **New Resource:** `alicloud_event_bridge_event_source_v2` ([#9414](https://github.com/aliyun/terraform-provider-alicloud/issues/9414))
- **New Resource:** `alicloud_alikafka_scheduled_scaling_rule` ([#9416](https://github.com/aliyun/terraform-provider-alicloud/issues/9416))
- **New Data Source:** `alicloud_cs_clusters` ([#9412](https://github.com/aliyun/terraform-provider-alicloud/issues/9412))

ENHANCEMENTS:

- resource/alicloud_wafv3_domain: Added the field redirect.max_body_size, redirect.http2_origin, redirect.http2_origin_max_concurrency. ([#9396](https://github.com/aliyun/terraform-provider-alicloud/issues/9396))
- resource/alicloud_sls_machine_group: mark machine_list unordered. ([#9398](https://github.com/aliyun/terraform-provider-alicloud/issues/9398))
- resource/alicloud_wafv3_defense_template: defense_scene support waf_base. ([#9401](https://github.com/aliyun/terraform-provider-alicloud/issues/9401))
- resource/alicloud_ram_security_preference: Add support for max_idle_days_for_access_keys and max_idle_days_for_users. ([#9402](https://github.com/aliyun/terraform-provider-alicloud/issues/9402))
- resource/alicloud_wafv3_defense_rule: Added the field auto_update, waf_base_config, codec_list. ([#9403](https://github.com/aliyun/terraform-provider-alicloud/issues/9403))
- resource/alicloud_security_group: Add computed to resource_group_id. ([#9406](https://github.com/aliyun/terraform-provider-alicloud/issues/9406))
- resource/alicloud_ssl_certificates_service_pca_certificate: Added the field crl_day, enable_crl, path_len_constraint, certificate_type, parent_identifier, extended_key_usages; Supported for new action CreateSubCACertificate. ([#9408](https://github.com/aliyun/terraform-provider-alicloud/issues/9408))
- resource/alicloud_threat_detection_instance: Added the field post_paid_host_auto_bind, post_paid_host_auto_bind_version, post_pay_module_switch_obj; Deprecated the field post_pay_module_switch; Fixed post_pay_module_switch invalid error. ([#9410](https://github.com/aliyun/terraform-provider-alicloud/issues/9410))
- resource/alicloud_cloud_firewall_vpc_firewall_ips_config: Update document. ([#9418](https://github.com/aliyun/terraform-provider-alicloud/issues/9418))
- resource/alicloud_nas_access_group: Refactored the resource nas_access_group. ([#9425](https://github.com/aliyun/terraform-provider-alicloud/issues/9425))
- resource/alicloud_cs_managed_kubernetes: Added the field upgrade_policy, control_plane_only; resource/alicloud_cs_kubernetes_node_pool: Added the field pause_policy, batch_interval, node_names, upgrade_policy, kubernetes_version, use_replace, runtime, image_id, runtime_version. ([#9420](https://github.com/aliyun/terraform-provider-alicloud/issues/9420))
- testcase: Improved alicloud_cloud_firewall_instance_v2 International testcase. ([#9411](https://github.com/aliyun/terraform-provider-alicloud/issues/9411))
- docs: Deprecated resource cloud_firewall_instance, event_bridge_event_source. ([#9417](https://github.com/aliyun/terraform-provider-alicloud/issues/9417))

BUG FIXES:

- resource/alicloud_route_table: Fixed bug while creating with route_propagation_enable valued false. ([#9394](https://github.com/aliyun/terraform-provider-alicloud/issues/9394))
- resource/alicloud_rocketmq_instance: Fixed the creation error caused by field product_info.send_receive_ratio. ([#9399](https://github.com/aliyun/terraform-provider-alicloud/issues/9399))

## 1.268.0 (January 13, 2026)

- **New Resource:** `alicloud_rds_ai_instance` ([#9392](https://github.com/aliyun/terraform-provider-alicloud/issues/9392))

ENHANCEMENTS:

- resource/alicloud_mongodb_sharding_instance: Added the field parameters. ([#9348](https://github.com/aliyun/terraform-provider-alicloud/issues/9348))
- resource/alicloud_ess_eci_scaling_configuration: add an attribute of override. ([#9360](https://github.com/aliyun/terraform-provider-alicloud/issues/9360))
- resource/alicloud_threat_detection_oss_scan_config: optimize property get set. ([#9363](https://github.com/aliyun/terraform-provider-alicloud/issues/9363))
- resource/alicloud_cr_ee_instance: Add support for quota. ([#9366](https://github.com/aliyun/terraform-provider-alicloud/issues/9366))
- resource/alicloud_alikafka_consumer_group: Refactored the resource alicloud_alikafka_consumer_group; Added the field remark, create_time, region_id; Deprecated the field description. ([#9373](https://github.com/aliyun/terraform-provider-alicloud/issues/9373))
- resource/alicloud_instance: Removed the ForceNew for field key_name; Fixed the diff error caused by system_disk_auto_snapshot_policy_id. ([#9378](https://github.com/aliyun/terraform-provider-alicloud/issues/9378))
- resource/alicloud_hbr_policy_binding: Update CRUD and document. ([#9380](https://github.com/aliyun/terraform-provider-alicloud/issues/9380))
- resource/alicloud_drds_polardbx_instance: Added the field description, engine_version, is_read_db_instance, primary_db_instance_name, region_id. ([#9383](https://github.com/aliyun/terraform-provider-alicloud/issues/9383))
- resource/alicloud_resource_manager_shared_resource: Added the field permission_name, resource_arn. ([#9384](https://github.com/aliyun/terraform-provider-alicloud/issues/9384))
- resource/alicloud_hbr_policy: Add support for tag_filters and data_source_filters #9382. ([#9386](https://github.com/aliyun/terraform-provider-alicloud/issues/9386))
- resource/alicloud_cen_transit_router_cidr: Added expected error code OperationFailed.CidrNotExist. ([#9387](https://github.com/aliyun/terraform-provider-alicloud/issues/9387))
- resource/alicloud_resource_manager_resource_share: Added the field resource_arns. ([#9390](https://github.com/aliyun/terraform-provider-alicloud/issues/9390))
- docs: Improves vpc description. ([#9371](https://github.com/aliyun/terraform-provider-alicloud/issues/9371))
- docs: Update oss_buckets document. ([#9372](https://github.com/aliyun/terraform-provider-alicloud/issues/9372))
- docs: Update eci_zones document. ([#9374](https://github.com/aliyun/terraform-provider-alicloud/issues/9374))
- docs: update alicloud_havip_attachment example. ([#9375](https://github.com/aliyun/terraform-provider-alicloud/issues/9375))
- docs: repair broken links in resource manager resource share. ([#9391](https://github.com/aliyun/terraform-provider-alicloud/issues/9391))

BUG FIXES:

- resource/alicloud_cdn_domain_config: Fixed the diff error caused by field function_args. ([#9364](https://github.com/aliyun/terraform-provider-alicloud/issues/9364))
- resource/alicloud_click_house_db_cluster: fix update db_cluster_access_white_list. ([#9370](https://github.com/aliyun/terraform-provider-alicloud/issues/9370))
- resource/alicloud_gpdb_jdbc_data_source: Fixed the test. ([#9379](https://github.com/aliyun/terraform-provider-alicloud/issues/9379))
- resource/alicloud_gpdb_streaming_data_service: Fixed the test. ([#9381](https://github.com/aliyun/terraform-provider-alicloud/issues/9381))

## 1.267.0 (December 30, 2025)

- **New Resource:** `alicloud_config_aggregate_remediation` ([#9296](https://github.com/aliyun/terraform-provider-alicloud/issues/9296))
- **New Resource:** `alicloud_kms_value_added_service` ([#9322](https://github.com/aliyun/terraform-provider-alicloud/issues/9322))
- **New Resource:** `alicloud_nas_protocol_service` ([#9332](https://github.com/aliyun/terraform-provider-alicloud/issues/9332))
- **New Resource:** `alicloud_nas_protocol_mount_target` ([#9334](https://github.com/aliyun/terraform-provider-alicloud/issues/9334))
- **New Resource:** `alicloud_threat_detection_check_config` ([#9350](https://github.com/aliyun/terraform-provider-alicloud/issues/9350))
- **New Data Source:** `alicloud_threat_detection_check_structures` ([#9340](https://github.com/aliyun/terraform-provider-alicloud/issues/9340))
- **New Data Source:** `alicloud_threat_detection_check_item_configs` ([#9341](https://github.com/aliyun/terraform-provider-alicloud/issues/9341))

ENHANCEMENTS:

- resource/alicloud_eflo_hyper_node: supports to extend cluster and shrink cluster for hyper node. ([#9274](https://github.com/aliyun/terraform-provider-alicloud/issues/9274))
- resource/alicloud_cloud_firewall_vpc_firewall_control_policy: Refactored the resource alicloud_cloud_firewall_vpc_firewall_control_policy; Added the field application_name_list, domain_resolve_type, end_time, repeat_days, repeat_end_time, repeat_start_time, repeat_type, start_time, create_time. ([#9326](https://github.com/aliyun/terraform-provider-alicloud/issues/9326))
- resource/alicloud_elasticsearch_instance: Added the field arch_type, auto_renew_duration, client_node_configuration, disk_type, amount, spec, disk, create_time, data_node_configuration, disk_encryption. ([#9328](https://github.com/aliyun/terraform-provider-alicloud/issues/9328))
- resource/alicloud_instance: Added the field cpu_options. ([#9329](https://github.com/aliyun/terraform-provider-alicloud/issues/9329))
- resource/alicloud_nas_file_system: Added the field redundancy_type, redundancy_vswitch_ids. ([#9330](https://github.com/aliyun/terraform-provider-alicloud/issues/9330))
- resource/alicloud_nas_fileset: Add retry code; resource/alicloud_nas_protocol_service: Add retry code. ([#9333](https://github.com/aliyun/terraform-provider-alicloud/issues/9333))
- resource/alicloud_nas_protocol_service: Refactored the resource and improve the docs. ([#9345](https://github.com/aliyun/terraform-provider-alicloud/issues/9345))
- resource/alicloud_nas_fileset: Added the field create_time, deletion_protection. ([#9347](https://github.com/aliyun/terraform-provider-alicloud/issues/9347))
- resource/alicloud_oss_bucket_https_config: Added the field cipher_suit. ([#9352](https://github.com/aliyun/terraform-provider-alicloud/issues/9352))
- resource/alicloud_cen_bandwidth_package: Added the field auto_renew. ([#9354](https://github.com/aliyun/terraform-provider-alicloud/issues/9354))
- resource/alicloud_alidns_record: Removed the type enums limitation. ([#9355](https://github.com/aliyun/terraform-provider-alicloud/issues/9355))
- docs: Improves subcategory for ehpc. ([#9325](https://github.com/aliyun/terraform-provider-alicloud/issues/9325))
- docs: Improves description for vpc_network_acl. ([#9351](https://github.com/aliyun/terraform-provider-alicloud/issues/9351))
- docs: Improves description for ram_group_membership. ([#9353](https://github.com/aliyun/terraform-provider-alicloud/issues/9353))
- docs: update the version to 1.267.0. ([#9356](https://github.com/aliyun/terraform-provider-alicloud/issues/9356))

BUG FIXES:

- resource/alicloud_db_database: Fixed the field and test. ([#9298](https://github.com/aliyun/terraform-provider-alicloud/issues/9298))
- resource/alicloud_esa_*: Fix non-constant format string in call to fmt.Sprintf. ([#9344](https://github.com/aliyun/terraform-provider-alicloud/issues/9344))
- resource/alicloud_oss_bucket_cname: Fixed bug while update certificate. ([#9357](https://github.com/aliyun/terraform-provider-alicloud/issues/9357))

## 1.266.0 (December 19, 2025)

- **New Resource:** `alicloud_open_api_explorer_api_mcp_server` ([#9277](https://github.com/aliyun/terraform-provider-alicloud/issues/9277))
- **New Resource:** `alicloud_ehpc_cluster_v2` ([#9297](https://github.com/aliyun/terraform-provider-alicloud/issues/9297))
- **New Resource:** `alicloud_mongodb_node` ([#9303](https://github.com/aliyun/terraform-provider-alicloud/issues/9303))
- **New Resource:** `alicloud_gpdb_supabase_project` ([#9306](https://github.com/aliyun/terraform-provider-alicloud/issues/9306))
- **New Resource:** `alicloud_polardb_global_security_ip_group` ([#9312](https://github.com/aliyun/terraform-provider-alicloud/issues/9312))
- **New Resource:** `alicloud_cs_kubernetes_policy_instance` ([#9313](https://github.com/aliyun/terraform-provider-alicloud/issues/9313))
- **New Resource:** `alicloud_esa_http_incoming_request_header_modification_rule` ([#9246](https://github.com/aliyun/terraform-provider-alicloud/issues/9246))
- **New Resource:** `alicloud_esa_http_incoming_response_header_modification_rule` ([#9247](https://github.com/aliyun/terraform-provider-alicloud/issues/9247))
- **New Resource:** `alicloud_redis_backup` ([#9317](https://github.com/aliyun/terraform-provider-alicloud/issues/9317))
- **New Resource:** `alicloud_config_report_template` ([#9319](https://github.com/aliyun/terraform-provider-alicloud/issues/9319))
- **New Resource:** `alicloud_ehpc_queue` ([#9323](https://github.com/aliyun/terraform-provider-alicloud/issues/9323))

ENHANCEMENTS:

- provider: Supported new authentication OAuth and External. ([#9287](https://github.com/aliyun/terraform-provider-alicloud/issues/9287))
- client: Update openapiexplorer endpoint. ([#9278](https://github.com/aliyun/terraform-provider-alicloud/issues/9278))
- resource/alicloud_cs_kubernetes_node_pool: Added the field auto_mode, instance_metadata_options etc; resource/alicloud_cs_managed_kubernetes: Mark deletion_protection as Computed. ([#9271](https://github.com/aliyun/terraform-provider-alicloud/issues/9271))
- resource/alicloud_schedulerx_namespace: Support modify description and namespace_name. ([#9276](https://github.com/aliyun/terraform-provider-alicloud/issues/9276))
- resource/alicloud_amqp_instance: Refactored the resource alicloud_amqp_instance; Added the field edition, provisioned_capacity. ([#9281](https://github.com/aliyun/terraform-provider-alicloud/issues/9281))
- resource/alicloud_resource_manager_account: Added retry strategy for error code NotSupportedOperation.PreCheckingAccount; resource/alicloud_resource_manager_control_policy_attachment: Added retry strategy for error code ConcurrentCallNotSupported; resource/alicloud_resource_manager_folder: Added retry strategy for error code ConcurrentCallNotSupported; resource/alicloud_resource_manager_handshake: Added retry strategy for error code ConcurrentCallNotSupported; resource/alicloud_resource_manager_resource_directory: Added retry strategy for error code ConcurrentCallNotSupported. ([#9290](https://github.com/aliyun/terraform-provider-alicloud/issues/9290))
- resource/alicloud_actiontrail_trail: Refactored the resource and improve the docs. ([#9291](https://github.com/aliyun/terraform-provider-alicloud/issues/9291))
- resource/alicloud_fcv3_function: Added the field idle_timeout. ([#9292](https://github.com/aliyun/terraform-provider-alicloud/issues/9292))
- resource/alicloud_vpc_network_acl_attachment: Add retry code OperationDenied.NetworkAclAttachmentInMiddleStatus. ([#9293](https://github.com/aliyun/terraform-provider-alicloud/issues/9293))
- resource/alicloud_hologram_instance: Added the field enable_ssl. ([#9294](https://github.com/aliyun/terraform-provider-alicloud/issues/9294))
- resource/alicloud_actiontrail_history_delivery_job: Added the field create_time. ([#9295](https://github.com/aliyun/terraform-provider-alicloud/issues/9295))
- resource/alicloud_rds_account: add new filed check_policy. ([#9299](https://github.com/aliyun/terraform-provider-alicloud/issues/9299))
- resource/alicloud_ssl_certificates_service_pca_certificate: Added the field resource_group_id, tags, alias_name. ([#9300](https://github.com/aliyun/terraform-provider-alicloud/issues/9300))
- resource/alicloud_lindorm_instance_v2: Added the field white_ip_list. ([#9302](https://github.com/aliyun/terraform-provider-alicloud/issues/9302))
- resource/alicloud_alikafka_sasl_user: Refactored the resource alicloud_alikafka_sasl_user; Added the field mechanism. ([#9307](https://github.com/aliyun/terraform-provider-alicloud/issues/9307))
- resource/alicloud_esa_site: Added the field paused. ([#9310](https://github.com/aliyun/terraform-provider-alicloud/issues/9310))
- resource/alicloud_network_acl: Add retry code OperationDenied.NetworkAclAttachmentInMiddleStatus. ([#9314](https://github.com/aliyun/terraform-provider-alicloud/issues/9314))
- resource/alicloud_kms_instance: Fix bug while creating instance failed. ([#9320](https://github.com/aliyun/terraform-provider-alicloud/issues/9320))
- resource/alicloud_db_instance: dbinstance role_arn delete forcenew. ([#9321](https://github.com/aliyun/terraform-provider-alicloud/issues/9321))
- data-source/alicloud_privatelink_vpc_endpoint_services: Refactored the data source alicloud_privatelink_vpc_endpoint_services; Removed the default value of the field auto_accept_connection; Improved alicloud_privatelink_vpc_endpoint_services testcase and document. ([#9283](https://github.com/aliyun/terraform-provider-alicloud/issues/9283))
- data-source/alicloud_kms_instances: add new attribute instance_name. ([#9288](https://github.com/aliyun/terraform-provider-alicloud/issues/9288))
- docs: add explorer link. ([#9301](https://github.com/aliyun/terraform-provider-alicloud/issues/9301))
- docs: fix explorer link. ([#9304](https://github.com/aliyun/terraform-provider-alicloud/issues/9304))
- docs: Improves description for redis_backup. ([#9318](https://github.com/aliyun/terraform-provider-alicloud/issues/9318))

BUG FIXES:

- resource/alicloud_express_connect_virtual_border_router: Fixed the diff error caused by field bandwidth. ([#9275](https://github.com/aliyun/terraform-provider-alicloud/issues/9275))
- resource/alicloud_eipanycast_anycast_eip_address: Fixed bug while deleting anycast_eip_address. ([#9285](https://github.com/aliyun/terraform-provider-alicloud/issues/9285))
- resource/alicloud_amqp_queue: Fixed the read error. ([#9286](https://github.com/aliyun/terraform-provider-alicloud/issues/9286))
- resource/alicloud_schedulerx_app_group: Fixed the read invalid error caused by enable_log. ([#9315](https://github.com/aliyun/terraform-provider-alicloud/issues/9315))

## 1.265.0 (December 05, 2025)

- **New Resource:** `alicloud_cr_scan_rule` ([#9190](https://github.com/aliyun/terraform-provider-alicloud/issues/9190))
- **New Resource:** `alicloud_cr_storage_domain_routing_rule` ([#9265](https://github.com/aliyun/terraform-provider-alicloud/issues/9265))
- **New Resource:** `alicloud_realtime_compute_deployment` ([#9266](https://github.com/aliyun/terraform-provider-alicloud/issues/9266))
- **New Resource:** `alicloud_realtime_compute_job` ([#9266](https://github.com/aliyun/terraform-provider-alicloud/issues/9266))

ENHANCEMENTS:

- resource/alicloued_esa_waf_rule: Refactored the resource and improve the docs. ([#9238](https://github.com/aliyun/terraform-provider-alicloud/issues/9238))
- resource/alicloud_ess_server_group_attachment: add error code retry. ([#9240](https://github.com/aliyun/terraform-provider-alicloud/issues/9240))
- resource/alicloud_polardb_account: Refactored the resource alicloud_polardb_account; Added the field account_lock_state, account_password_valid_time, status. ([#9245](https://github.com/aliyun/terraform-provider-alicloud/issues/9245))
- resource/alicloud_esa_waiting_room_rule: Change site_id attribute type to TypeString. ([#9251](https://github.com/aliyun/terraform-provider-alicloud/issues/9251))
- resource/alicloud_esa_cache_rule: Change site_id attribute type to TypeString. ([#9252](https://github.com/aliyun/terraform-provider-alicloud/issues/9252))
- resource/alicloud_esa_https_application_configuration: Change site_id attribute type to TypeString. ([#9253](https://github.com/aliyun/terraform-provider-alicloud/issues/9253))
- resource/alicloud_esa_origin_client_certificate: Change site_id attribute type to TypeString. ([#9254](https://github.com/aliyun/terraform-provider-alicloud/issues/9254))
- resource/alicloud_esa_edge_container_app_record: Change site_id attribute type to TypeString. ([#9255](https://github.com/aliyun/terraform-provider-alicloud/issues/9255))
- resource/alicloud_esa_transport_layer_application: Change site_id attribute type to TypeString. ([#9256](https://github.com/aliyun/terraform-provider-alicloud/issues/9256))
- resource/alicloud_polardb_database: Refactored the resource alicloud_polardb_database; Added the field collate, ctype, status; Removed the ForceNew for field account_name. ([#9257](https://github.com/aliyun/terraform-provider-alicloud/issues/9257))
- resource/alicloud_esa_version: Change site_id attribute type to TypeString. ([#9258](https://github.com/aliyun/terraform-provider-alicloud/issues/9258))
- resource/alicloud_esa_routine_related_record: Refactored the resource and improve the docs. ([#9259](https://github.com/aliyun/terraform-provider-alicloud/issues/9259))
- resource/alicloud_esa_video_processing: Change site_id attribute type to TypeString. ([#9260](https://github.com/aliyun/terraform-provider-alicloud/issues/9260))
- resource/alicloud_esa_client_certificate: Refactored the resource and improve the docs. ([#9261](https://github.com/aliyun/terraform-provider-alicloud/issues/9261))
- resource/alicloud_esa_https_basic_configuration: Change site_id attribute type to TypeString. ([#9263](https://github.com/aliyun/terraform-provider-alicloud/issues/9263))
- resource/alicloud_esa_origin_rule: Change site_id attribute type to TypeString. ([#9264](https://github.com/aliyun/terraform-provider-alicloud/issues/9264))
- resource/alicloud_esa_redirect_rule: Change site_id attribute type to TypeString. ([#9268](https://github.com/aliyun/terraform-provider-alicloud/issues/9268))
- resource/alicloud_esa_routine_route: Added the field fallback. ([#9269](https://github.com/aliyun/terraform-provider-alicloud/issues/9269))
- resource/alicloud_esa_http_response_header_modification_rule: Change site_id attribute type to TypeString. ([#9270](https://github.com/aliyun/terraform-provider-alicloud/issues/9270))
- resource/alicloud_eflo_node: supports creating pay-as-you-go node and upgrading node type. ([#9273](https://github.com/aliyun/terraform-provider-alicloud/issues/9273))
- testcase: Improves test for common utils. ([#9249](https://github.com/aliyun/terraform-provider-alicloud/issues/9249))
- testcase: Improves test for common utils. ([#9250](https://github.com/aliyun/terraform-provider-alicloud/issues/9250))

BUG FIXES:

- resource/alicloud_amqp_binding: Fixed the read error. ([#9241](https://github.com/aliyun/terraform-provider-alicloud/issues/9241))
- resource/alicloud_db_instance: tags bug fix. ([#9242](https://github.com/aliyun/terraform-provider-alicloud/issues/9242))

## 1.264.0 (November 28, 2025)

- **New Resource:** `alicloud_milvus_instance` ([#9153](https://github.com/aliyun/terraform-provider-alicloud/issues/9153))
- **New Resource:** `alicloud_eflo_hyper_node` ([#9214](https://github.com/aliyun/terraform-provider-alicloud/issues/9214))
- **New Resource:** `alicloud_polar_db_extension` ([#9227](https://github.com/aliyun/terraform-provider-alicloud/issues/9227))
- **New Resource:** `alicloud_cloud_firewall_private_dns` ([#9232](https://github.com/aliyun/terraform-provider-alicloud/issues/9232))
- **New Data Source:** `alicloud_fcv3_functions` ([#9223](https://github.com/aliyun/terraform-provider-alicloud/issues/9223))

ENHANCEMENTS:

- resource/alicloud_config_aggregate_config_rule: Removed the config_rule_trigger_types enums limitation. ([#9128](https://github.com/aliyun/terraform-provider-alicloud/issues/9128))
- resource/alicloud_kms_instance: Refactored the resource and improve the docs. ([#9148](https://github.com/aliyun/terraform-provider-alicloud/issues/9148))
- resource/alicloud_esa_site_delivery_task: Change site_id attribute type to TypeString. ([#9201](https://github.com/aliyun/terraform-provider-alicloud/issues/9201))
- resource/alicloud_esa_waiting_room_event: Change site_id attribute type to TypeString. ([#9208](https://github.com/aliyun/terraform-provider-alicloud/issues/9208))
- resource/alicloud_esa_origin_protection: Change site_id attribute type to TypeString. ([#9212](https://github.com/aliyun/terraform-provider-alicloud/issues/9212))
- resource/alicloud_realtime_compute_vvp_instance: Added the field resource_id. ([#9218](https://github.com/aliyun/terraform-provider-alicloud/issues/9218))
- resource/alicloud_alb_rule: Supported rule_actions.forward_group_config.server_group_tuples.weight set to 0. ([#9224](https://github.com/aliyun/terraform-provider-alicloud/issues/9224))
- resource/alicloud_actiontrail_trail: Added the field data_event_trail_region, event_selectors. ([#9229](https://github.com/aliyun/terraform-provider-alicloud/issues/9229))
- resource/alicloud_kms_instance: support set log and log_storage for PayAsYouGo instance. ([#9230](https://github.com/aliyun/terraform-provider-alicloud/issues/9230))
- resource/alicloud_esa_rewrite_url_rule: Changed the field site_id from TypeInt to TypeString; Removed the rewrite_query_string_type, rewrite_uri_type enums limitation; Improved alicloud_esa_rewrite_url_rule testcase. ([#9231](https://github.com/aliyun/terraform-provider-alicloud/issues/9231))
- resource/alicloud_esa_image_transform: Change site_id attribute type to TypeString. ([#9234](https://github.com/aliyun/terraform-provider-alicloud/issues/9234))
- resource/alicloud_esa_url_observation: Change site_id attribute type to TypeString. ([#9236](https://github.com/aliyun/terraform-provider-alicloud/issues/9236))
- data-source/alicloud_resource_manager_accounts: add new attribute deletion_status. ([#9225](https://github.com/aliyun/terraform-provider-alicloud/issues/9225))

BUG FIXES:

- resource/alicloud_nlb_server_group_server_attachment: Fixed the update invalid error caused by weight; Improved alicloud_nlb_server_group_server_attachment testcase. ([#9205](https://github.com/aliyun/terraform-provider-alicloud/issues/9205))
- resource/alicloud_nlb_server_group: Fixed the update invalid error caused by health_check.health_check_enabled; Improved alicloud_nlb_server_group testcase. ([#9210](https://github.com/aliyun/terraform-provider-alicloud/issues/9210))

## 1.263.0 (November 21, 2025)

- **New Resource:** `alicloud_wafv3_defense_resource_group` ([#9157](https://github.com/aliyun/terraform-provider-alicloud/issues/9157))
- **New Resource:** `alicloud_eflo_vpd_grant_rule` ([#9168](https://github.com/aliyun/terraform-provider-alicloud/issues/9168))
- **New Resource:** `alicloud_cloud_firewall_ai_traffic_analysis_status` ([#9175](https://github.com/aliyun/terraform-provider-alicloud/issues/9175))

ENHANCEMENTS:

- provider: Supported new region us-southeast-1. ([#9165](https://github.com/aliyun/terraform-provider-alicloud/issues/9165))
- provider: Added new common function convertYamlToObject. ([#9167](https://github.com/aliyun/terraform-provider-alicloud/issues/9167))
- resource/alicloud_dts_synchronization_job: Support updating 'synchronization_job_parameter' on dts job. ([#9109](https://github.com/aliyun/terraform-provider-alicloud/issues/9109))
- resource/alicloud_ess_scaling_configuration: add attributes of minimum_cpu_core_count, maximum_cpu_core_count, minimum_memory_size, maximum_memory_size,minimum_eni_quantity,minimum_eni_private_ip_address_quantity,minimum_eni_ipv6_address_quantity,minimum_baseline_credit,minimum_gpu_amount,maximum_gpu_amount,dedicated_host_cluster_id, minimum_initial_credit, physical_processor_models,cpu_architectures, gpu_specs, instance_categories, instance_type_families and http_endpoint. ([#9121](https://github.com/aliyun/terraform-provider-alicloud/issues/9121))
- resource/alicloud_mongodb_account: Refactored the resource and improve the docs. ([#9149](https://github.com/aliyun/terraform-provider-alicloud/issues/9149))
- resource/alicloud_bastionhost_instance: Added the field slave_vswitch_id; Removed the ForceNew for field bandwidth. ([#9150](https://github.com/aliyun/terraform-provider-alicloud/issues/9150))
- resource/alicloud_express_connect_router_interface: Added the field auto_renew, fast_link_mode, opposite_interface_business_status, resource_group_id, tags. ([#9152](https://github.com/aliyun/terraform-provider-alicloud/issues/9152))
- resource/alicloud_mongodb_audit_policy: Refactored the resource and optimized docs. ([#9154](https://github.com/aliyun/terraform-provider-alicloud/issues/9154))
- resource/alicloud_express_connect_grant_rule_to_cen: Refactored the resource alicloud_express_connect_grant_rule_to_cen; Added the field create_time. ([#9155](https://github.com/aliyun/terraform-provider-alicloud/issues/9155))
- resource/alicloud_eflo_vpd: Refactored the resource alicloud_eflo_vpd; Added the field secondary_cidr_blocks, tags, region_id; Removed the ForceNew for field resource_group_id. ([#9156](https://github.com/aliyun/terraform-provider-alicloud/issues/9156))
- resource/alicloud_polardb_parameter_group: Added the field parameter_group_name. ([#9158](https://github.com/aliyun/terraform-provider-alicloud/issues/9158))
- resource/alicloud_log_store_index: sls index support new attributes. ([#9160](https://github.com/aliyun/terraform-provider-alicloud/issues/9160))
- resource/alicloud_mongodb_private_srv_network_address: Refactored the resource and improve the docs. ([#9164](https://github.com/aliyun/terraform-provider-alicloud/issues/9164))
- resource/alicloud_wafv3_defense_template: add resource_groups and test. ([#9170](https://github.com/aliyun/terraform-provider-alicloud/issues/9170))
- resource/alicloud_esa_http_request_header_modification_rule: Added the field type, sequence. ([#9171](https://github.com/aliyun/terraform-provider-alicloud/issues/9171))
- resource/alicloud_esa_origin_pool: Refactored the resource and improve the docs. ([#9172](https://github.com/aliyun/terraform-provider-alicloud/issues/9172))
- resource/alicloud_esa_site_origin_client_certificate: Refactored the resource and improve the docs. ([#9174](https://github.com/aliyun/terraform-provider-alicloud/issues/9174))
- resource/alicloud_esa_load_balancer: Change site_id to TypeString. ([#9176](https://github.com/aliyun/terraform-provider-alicloud/issues/9176))
- resource/alicloud_wafv3_domain: Added the field cname. ([#9177](https://github.com/aliyun/terraform-provider-alicloud/issues/9177))
- resource/alicloud_esa_origin_ca_certificate: Modify site_id to TypeString. ([#9178](https://github.com/aliyun/terraform-provider-alicloud/issues/9178))
- resource/alicloud_esa_waf_ruleset: Change site_id attribute type to TypeString. ([#9180](https://github.com/aliyun/terraform-provider-alicloud/issues/9180))
- resource/alicloud_esa_client_ca_certificate: Change site_id attribute type to TypeString. ([#9181](https://github.com/aliyun/terraform-provider-alicloud/issues/9181))
- resource/alicloud_esa_waiting_room: Change site_id attribute type to TypeString. ([#9182](https://github.com/aliyun/terraform-provider-alicloud/issues/9182))
- resource/alicloud_esa_scheduled_preload_job: Change site_id attribute type to TypeString. ([#9186](https://github.com/aliyun/terraform-provider-alicloud/issues/9186))
- resource/alicloud_esa_network_optimization: Change site_id attribute type to TypeString. ([#9187](https://github.com/aliyun/terraform-provider-alicloud/issues/9187))
- resource/alicloud_esa_compression_rule: Change site_id attribute type to TypeString. ([#9189](https://github.com/aliyun/terraform-provider-alicloud/issues/9189))
- resource/alicloud_express_connect_virtual_border_router: Refactored the resource alicloud_express_connect_virtual_border_router; Added the field mtu, resource_group_id, sitelink_enable, tags, create_time; Deprecated the field associated_physical_connections; Removed the field include_cross_account_vbr. ([#9192](https://github.com/aliyun/terraform-provider-alicloud/issues/9192))
- resource/alicloud_esa_record: Refactored the resource and improve the docs. ([#9196](https://github.com/aliyun/terraform-provider-alicloud/issues/9196))
- resource/alicloud_esa_certificate: Change site_id attribute type to TypeString. ([#9199](https://github.com/aliyun/terraform-provider-alicloud/issues/9199))
- docs: Improves description for polardb_parameter_group. ([#9161](https://github.com/aliyun/terraform-provider-alicloud/issues/9161))
- testcase: Improves test for common utils. ([#9183](https://github.com/aliyun/terraform-provider-alicloud/issues/9183))
- testcase: Improves test for common utils. ([#9184](https://github.com/aliyun/terraform-provider-alicloud/issues/9184))

BUG FIXES:

- resource/alicloud_rocketmq_instance: Fixed the create invalid error caused by tags. ([#9163](https://github.com/aliyun/terraform-provider-alicloud/issues/9163))
- resource/alicloud_ecs_instance_set: Fixed tags invalid error. ([#9173](https://github.com/aliyun/terraform-provider-alicloud/issues/9173))
- resource/alicloud_wafv3_defense_resource_group: Fixed set Description. ([#9191](https://github.com/aliyun/terraform-provider-alicloud/issues/9191))
- resource/alicloud_polardb_cluster: fix clone_data_point value range check. ([#9197](https://github.com/aliyun/terraform-provider-alicloud/issues/9197))
- resource/alicloud_ims_oidc_provider: Fixed bug while increase to 5 new fingerprints. ([#9198](https://github.com/aliyun/terraform-provider-alicloud/issues/9198))

## 1.262.1 (November 7, 2025)

ENHANCEMENTS:

- client: support pop endpoint for fc. ([#9120](https://github.com/aliyun/terraform-provider-alicloud/issues/9120))
- resource/alicloud_alikafka_topic: Refactored the resource alicloud_alikafka_topic; Added the field configs, status, region_id, create_time. ([#9123](https://github.com/aliyun/terraform-provider-alicloud/issues/9123))
- resource/alicloud_esa_rewrite_url_rule: Added the field sequence. ([#9125](https://github.com/aliyun/terraform-provider-alicloud/issues/9125))
- resource/alicloud_esa_http_response_header_modification_rule: Added the field sequence. ([#9131](https://github.com/aliyun/terraform-provider-alicloud/issues/9131))
- resource/alicloud_cloud_sso_user: Refactored the resource alicloud_cloud_sso_user; Added the field mfa_authentication_settings, password, tags, create_time. ([#9132](https://github.com/aliyun/terraform-provider-alicloud/issues/9132))
- resource/alicloud_esa_image_transform: Added the field sequence. ([#9135](https://github.com/aliyun/terraform-provider-alicloud/issues/9135))
- resource/alicloud_esa_network_optimization: Added the field sequence. ([#9138](https://github.com/aliyun/terraform-provider-alicloud/issues/9138))
- resource/alicloud_esa_origin_rule: Added the field follow302_enable, follow302_max_tries, follow302_retain_args, follow302_retain_header, follow302_target_host, origin_mtls, origin_read_timeout, origin_verify, range_chunk_size, sequence. ([#9139](https://github.com/aliyun/terraform-provider-alicloud/issues/9139))
- resource/alicloud_ess_scaling_group: add balance_mode and auto_rebalance. ([#9140](https://github.com/aliyun/terraform-provider-alicloud/issues/9140))
- resource/alicloud_esa_redirect_rule: Added the field sequence. ([#9143](https://github.com/aliyun/terraform-provider-alicloud/issues/9143))
- resource/alicloud_esa_https_basic_configuration: Added the field sequence. ([#9144](https://github.com/aliyun/terraform-provider-alicloud/issues/9144))
- resource/alicloud_esa_https_application_configuration: Added the field https_no_sni_deny, https_sni_verify, https_sni_whitelist, sequence. ([#9145](https://github.com/aliyun/terraform-provider-alicloud/issues/9145))
- data-source/alicloud_ram_roles: Refactored the data source alicloud_ram_roles; Added the field tags; Improved alicloud_ram_roles testcase and document. ([#9124](https://github.com/aliyun/terraform-provider-alicloud/issues/9124))
- data-source/alicloud_ram_policies: Refactored the data source alicloud_ram_policies; Added the field tags; Removed the field user_name; Improved alicloud_ram_policies testcase and document. ([#9127](https://github.com/aliyun/terraform-provider-alicloud/issues/9127))
- docs: improve the examples for ess. ([#9073](https://github.com/aliyun/terraform-provider-alicloud/issues/9073))
- docs: improve the examples. ([#9087](https://github.com/aliyun/terraform-provider-alicloud/issues/9087))
- docs: Improves description for esa_rate_plan_instance. ([#9142](https://github.com/aliyun/terraform-provider-alicloud/issues/9142))
- testcase: Improves test for vpc_network_acl_attachment. ([#9146](https://github.com/aliyun/terraform-provider-alicloud/issues/9146))

BUG FIXES:

- resource/alicloud_alb_server_group: Fix bug while set servers more than 20 instances. ([#9126](https://github.com/aliyun/terraform-provider-alicloud/issues/9126))
- resource/alicloud_ess_scaling_group: fix health_check_types. ([#9129](https://github.com/aliyun/terraform-provider-alicloud/issues/9129))
- resource/alicloud_instance: Fixed the import error caused by field system_disk_bursting_enabled. ([#9130](https://github.com/aliyun/terraform-provider-alicloud/issues/9130))

## 1.262.0 (October 31, 2025)

- **New Resource:** `alicloud_star_rocks_node_group` ([#9061](https://github.com/aliyun/terraform-provider-alicloud/issues/9061))
- **New Resource:** `alicloud_esa_load_balancer` ([#9082](https://github.com/aliyun/terraform-provider-alicloud/issues/9082))
- **New Resource:** `alicloud_polardb_zonal_endpoint` ([#9086](https://github.com/aliyun/terraform-provider-alicloud/issues/9086))
- **New Resource:** `alicloud_polardb_zonal_account` ([#9091](https://github.com/aliyun/terraform-provider-alicloud/issues/9091))
- **New Resource:** `alicloud_resource_manager_multi_account_delivery_channel` ([#9101](https://github.com/aliyun/terraform-provider-alicloud/issues/9101))
- **New Resource:** `alicloud_resource_manager_delivery_channel` ([#9102](https://github.com/aliyun/terraform-provider-alicloud/issues/9102))
- **New Data Source:** `alicloud_sls_indexs` ([#9084](https://github.com/aliyun/terraform-provider-alicloud/issues/9084))
- **New Data Source:** `alicloud_cloud_firewall_tls_inspect_ca_certificates` ([#9089](https://github.com/aliyun/terraform-provider-alicloud/issues/9089))

ENHANCEMENTS:

- resource/alicloud_security_group_rule: Supported ip_protocol set to icmpv6. ([#9074](https://github.com/aliyun/terraform-provider-alicloud/issues/9074))
- resource/alicloud_cr_ee_instance: Optimized code implementation and docs. ([#9075](https://github.com/aliyun/terraform-provider-alicloud/issues/9075))
- resource/alicloud_cms_site_monitor: Refactored the resource alicloud_cms_site_monitor; Added the field agent_group, isp_cities.type, custom_schedule, status; Deprecated the field task_state, create_time, update_time, alert_ids; Changed the field isp_cities.city, isp_cities.isp from Required to Optional. ([#9079](https://github.com/aliyun/terraform-provider-alicloud/issues/9079))
- resource/alicloud_ens_load_balancer: Refactored the resource alicloud_ens_load_balancer; Supported action setting ClientToken; Improved alicloud_ens_load_balancer testcase. ([#9081](https://github.com/aliyun/terraform-provider-alicloud/issues/9081))
- resource/alicloud_sae_application: add success_failure_threshold. ([#9083](https://github.com/aliyun/terraform-provider-alicloud/issues/9083))
- resource/alicloud_cms_site_monitor: Added the field option_json; Deprecated the field options_json. ([#9085](https://github.com/aliyun/terraform-provider-alicloud/issues/9085))
- resource/alicloud_vpc_gateway_endpoint: mark route_tables as Computed. ([#9094](https://github.com/aliyun/terraform-provider-alicloud/issues/9094))
- resource/alicloud_eci_container_group: Added the field ephemeral_storage. ([#9095](https://github.com/aliyun/terraform-provider-alicloud/issues/9095))
- resource/alicloud_oss_bucket_replication: add the field rtc. ([#9097](https://github.com/aliyun/terraform-provider-alicloud/issues/9097))
- resource/alicloud_esa_cache_rule: Added the field sequence. ([#9098](https://github.com/aliyun/terraform-provider-alicloud/issues/9098))
- resource/alicloud_esa_certificate: Improve the docs. ([#9099](https://github.com/aliyun/terraform-provider-alicloud/issues/9099))
- resource/alicloud_dts_instance: Improved the destination_endpoint_engine_name enums limitation. ([#9100](https://github.com/aliyun/terraform-provider-alicloud/issues/9100))
- resource/alicloud_esa_compression_rule: Added the field sequence. ([#9103](https://github.com/aliyun/terraform-provider-alicloud/issues/9103))
- resource/alicloud_oss_bucket_logging: Added the field logging_role. ([#9108](https://github.com/aliyun/terraform-provider-alicloud/issues/9108))
- resource/alicloud_wafv3_defense_rule: Added the field gray_config, gray_target, gray_rate. ([#9110](https://github.com/aliyun/terraform-provider-alicloud/issues/9110))
- resource/alicloud_config_aggregator: Refactored the resource alicloud_config_aggregator; Added the field folder_id, create_time. ([#9111](https://github.com/aliyun/terraform-provider-alicloud/issues/9111))
- resource/alicloud_lindorm_instance_v2: Added the field auto_renew_duration, duration, pricing_cycle. ([#9113](https://github.com/aliyun/terraform-provider-alicloud/issues/9113))
- resource/alicloud_ga_endpoint_group: Added the field endpoint_configurations.vpc_id, endpoint_configurations.vswitch_ids; Supported endpoint_configurations.type set to IpTarget. ([#9114](https://github.com/aliyun/terraform-provider-alicloud/issues/9114))
- docs: Fix polardb_zonal_db_cluster version bug. ([#9077](https://github.com/aliyun/terraform-provider-alicloud/issues/9077))
- docs: Improves description for network_acl_entries. ([#9092](https://github.com/aliyun/terraform-provider-alicloud/issues/9092))
- docs: Improves description for ram_policy. ([#9093](https://github.com/aliyun/terraform-provider-alicloud/issues/9093))
- docs: resource/alicloud_polardb_cluster fix typo, Prepaid/Postpaid -> PrePaid/PostPaid. ([#9115](https://github.com/aliyun/terraform-provider-alicloud/issues/9115))
- docs: Improves available version info. ([#9117](https://github.com/aliyun/terraform-provider-alicloud/issues/9117))

BUG FIXES:

- resource/alicloud_db_instance: fix optimized_writes. ([#9088](https://github.com/aliyun/terraform-provider-alicloud/issues/9088))
- resource/alicloud_alikafka_instance: Fixed the create error caused by specifying only vswitch_ids without specifying vpc_id and vswitch_id. ([#9090](https://github.com/aliyun/terraform-provider-alicloud/issues/9090))
- resource/alicloud_event_bridge_event_source: Fixed the read error. ([#9104](https://github.com/aliyun/terraform-provider-alicloud/issues/9104))

## 1.261.0 (October 17, 2025)

- **New Resource:** `alicloud_ess_instance_refresh` ([#9033](https://github.com/aliyun/terraform-provider-alicloud/issues/9033))
- **New Resource:** `alicloud_polardb_zonal_db_cluster` ([#9050](https://github.com/aliyun/terraform-provider-alicloud/issues/9050))
- **New Resource:** `alicloud_esa_waf_rule` ([#9067](https://github.com/aliyun/terraform-provider-alicloud/issues/9067))
- **New Data Source:** `alicloud_cloud_sso_user_provisioning_events` ([#9056](https://github.com/aliyun/terraform-provider-alicloud/issues/9056))

ENHANCEMENTS:

- resource/alicloud_message_service_service: Support repeated creation without error. ([#9031](https://github.com/aliyun/terraform-provider-alicloud/issues/9031))
- resource/alicloud_adb_resource_group: Refactored the resource alicloud_adb_resource_group; Added the field cluster_mode, cluster_size_resource, engine, engine_params, max_cluster_count, max_compute_resource, min_cluster_count, min_compute_resource, port, connection_string, status. ([#9035](https://github.com/aliyun/terraform-provider-alicloud/issues/9035))
- resource/alicloud_lindorm_instance_v2: Changed the field engine_list, node_group to TypeSet. ([#9037](https://github.com/aliyun/terraform-provider-alicloud/issues/9037))
- resource/alicloud_express_connect_traffic_qos: Refactored the resource alicloud_express_connect_traffic_qos; Added the field resource_group_id, tags. ([#9039](https://github.com/aliyun/terraform-provider-alicloud/issues/9039))
- resource/alicloud_log_etl: support create new version for data process. ([#9041](https://github.com/aliyun/terraform-provider-alicloud/issues/9041))
- resource/alicloud_wafv3_defense_rule: Fixed bug while create with rate_limit.status valued null. ([#9045](https://github.com/aliyun/terraform-provider-alicloud/issues/9045))
- resource/alicloud_ecs_elasticity_assurance: Refactored the resource alicloud_ecs_elasticity_assurance; Added the field auto_renew, auto_renew_period, auto_renew_period_unit, region_id; Removed the ForceNew for field instance_amount, private_pool_options_name. ([#9046](https://github.com/aliyun/terraform-provider-alicloud/issues/9046))
- resource/alicloud_express_connect_vbr_pconn_association: Refactored the resource and improve the docs. ([#9048](https://github.com/aliyun/terraform-provider-alicloud/issues/9048))
- resource/alicloud_common_bandwidth_package_attachment: Supported bandwidth_package_bandwidth set to Cancelled; Deprecated the field cancel_common_bandwidth_package_ip_bandwidth. ([#9049](https://github.com/aliyun/terraform-provider-alicloud/issues/9049))
- resource/alicloud_vpc_bgp_group: Added the field clear_auth_key, ip_version, region_id, route_limit. ([#9051](https://github.com/aliyun/terraform-provider-alicloud/issues/9051))
- resource/alicloud_vpc_vbr_ha: Added the field create_time, region_id. ([#9057](https://github.com/aliyun/terraform-provider-alicloud/issues/9057))
- resource/alicloud_eflo_node: Added the field machine_type, payment_type, region_id, install_pai. ([#9058](https://github.com/aliyun/terraform-provider-alicloud/issues/9058))
- resource/alicloud_network_acl: Add retry code; resource/alicloud_vpc_network_acl_attachment: Add retry code. ([#9059](https://github.com/aliyun/terraform-provider-alicloud/issues/9059))
- resource/alicloud_express_connect_traffic_qos_queue: Refactored the resource and improve the docs. ([#9062](https://github.com/aliyun/terraform-provider-alicloud/issues/9062))
- resource/alicloud_ddoscoo_domain_resource: Added the field custom_headers. ([#9064](https://github.com/aliyun/terraform-provider-alicloud/issues/9064))
- resource/alicloud_resource_manager_resource_share: Added the field allow_external_targets, create_time, permission_names, resource_group_id, resources, resource_id, resource_type, tags, targets. ([#9066](https://github.com/aliyun/terraform-provider-alicloud/issues/9066))
- docs: Improved the document kvstore_account. ([#9038](https://github.com/aliyun/terraform-provider-alicloud/issues/9038))
- docs: Improves description for enhanced_nat_available_zones. ([#9047](https://github.com/aliyun/terraform-provider-alicloud/issues/9047))
- docs: Update express_connect_traffic_qos_rule content. ([#9060](https://github.com/aliyun/terraform-provider-alicloud/issues/9060))
- docs: Update example for cs_managed_kubernetes. ([#9069](https://github.com/aliyun/terraform-provider-alicloud/issues/9069))
- docs: Update example for cs_managed_kubernetes. ([#9070](https://github.com/aliyun/terraform-provider-alicloud/issues/9070))

## 1.260.1 (September 26, 2025)

ENHANCEMENTS:

- service: Fix bug for DescribeAckNodepool panic when input is invalid. ([#8988](https://github.com/aliyun/terraform-provider-alicloud/issues/8988))
- resource/alicloud_resource_manager_control_policy: add test cases. ([#8972](https://github.com/aliyun/terraform-provider-alicloud/issues/8972))
- resource/alicloud_kvstore_instance: Supported action setting Token or ClientToken. ([#9000](https://github.com/aliyun/terraform-provider-alicloud/issues/9000))
- resource/alicloud_ssl_certificates_service_certificate: Refactored the resource alicloud_ssl_certificates_service_certificate; Added the field encrypt_cert, encrypt_private_key, sign_cert, sign_private_key, resource_group_id, tags; Deprecated the field lang; Removed the ForceNew for field certificate_name, name. ([#9016](https://github.com/aliyun/terraform-provider-alicloud/issues/9016))
- resource/alicloud_hbr_policy_binding: Supported source_type set to OTS; resource/alicloud_hbr_vault: Added retry strategy for error code VaultBoundPolicyCannotBeDeleted. ([#9018](https://github.com/aliyun/terraform-provider-alicloud/issues/9018))
- resource/alicloud_alb_rule: Added retry strategy for error code ResourceInConfiguring.Listener. ([#9021](https://github.com/aliyun/terraform-provider-alicloud/issues/9021))
- resource/alicloud_amqp_queue: Added expected error code InstanceNotExist, InstanceIdNotExist. ([#9024](https://github.com/aliyun/terraform-provider-alicloud/issues/9024))
- resource/alicloud_kvstore_account: refactoring implement and fix testcase. ([#9026](https://github.com/aliyun/terraform-provider-alicloud/issues/9026))
- resource/alicloud_vpc_bgp_network: Refactored the resource alicloud_vpc_bgp_network; Added the field vpc_id. ([#9027](https://github.com/aliyun/terraform-provider-alicloud/issues/9027))
- resource/alicloud_apig_gateway: Added the field gateway_type, zones. ([#9030](https://github.com/aliyun/terraform-provider-alicloud/issues/9030))
- docs: Improved the document update version. ([#9028](https://github.com/aliyun/terraform-provider-alicloud/issues/9028))

BUG FIXES:

- resource/alicloud_instance: Fixed the update invalid error caused by renewal_status, auto_renew_period. ([#9003](https://github.com/aliyun/terraform-provider-alicloud/issues/9003))
- resource/alicloud_vpc_network_acl_attachment: Fixed bug while creating multiple resources. ([#9019](https://github.com/aliyun/terraform-provider-alicloud/issues/9019))
- data-source/alicloud_pvtz_service: Fixed the read error caused by state refresh. ([#9022](https://github.com/aliyun/terraform-provider-alicloud/issues/9022))

## 1.260.0 (September 19, 2025)

- **New Resource:** `alicloud_lindorm_instance_v2` ([#8982](https://github.com/aliyun/terraform-provider-alicloud/issues/8982))
- **New Resource:** `alicloud_sls_index` ([#8990](https://github.com/aliyun/terraform-provider-alicloud/issues/8990))
- **New Resource:** `alicloud_cloud_firewall_threat_intelligence_switch` ([#8991](https://github.com/aliyun/terraform-provider-alicloud/issues/8991))
- **New Resource:** `alicloud_esa_transport_layer_application` ([#9004](https://github.com/aliyun/terraform-provider-alicloud/issues/9004))
- **New Resource:** `alicloud_cloud_sso_user_provisioning` ([#9008](https://github.com/aliyun/terraform-provider-alicloud/issues/9008))
- **New Resource:** `alicloud_dms_airflow` ([#9011](https://github.com/aliyun/terraform-provider-alicloud/issues/9011))
- **New Resource:** `alicloud_esa_waf_ruleset` ([#9015](https://github.com/aliyun/terraform-provider-alicloud/issues/9015))

ENHANCEMENTS:

- service: Fix comments for oss service. ([#8977](https://github.com/aliyun/terraform-provider-alicloud/issues/8977))
- resource/alicloud_resource_manager_control_policy_attachment: add test cases. ([#8960](https://github.com/aliyun/terraform-provider-alicloud/issues/8960))
- resource/alicloud_resource_manager_handshake: add new attributes create_time. ([#8962](https://github.com/aliyun/terraform-provider-alicloud/issues/8962))
- resource/alicloud_eflo_node: handle node unsubscription exception. ([#8980](https://github.com/aliyun/terraform-provider-alicloud/issues/8980))
- resource/alicloud_mongodb_sharding_instance: Added the field encrypted, cloud_disk_encryption_key, encryptor_name, encryption_key, role_arn. ([#8981](https://github.com/aliyun/terraform-provider-alicloud/issues/8981))
- resource/alicloud_ecs_launch_template: Removed the ForceNew for field http_endpoint, http_tokens, http_put_response_hop_limit. ([#8983](https://github.com/aliyun/terraform-provider-alicloud/issues/8983))
- resource/alicloud_max_compute_tunnel_quota_timer: Deprecated resource alicloud_max_compute_tunnel_quota_timer. ([#8985](https://github.com/aliyun/terraform-provider-alicloud/issues/8985))
- resource/alicloud_nlb_server_group_server_attachment: Add retry codes. ([#8993](https://github.com/aliyun/terraform-provider-alicloud/issues/8993))
- resource/alicloud_cen_transit_router_vpc_attachment: Refactored the resource alicloud_cen_transit_router_vpc_attachment; Added the field region_id. ([#8997](https://github.com/aliyun/terraform-provider-alicloud/issues/8997))
- resource/alicloud_fcv3_function: Refactored the resource alicloud_fcv3_function; Added the field resource_group_id, instance_lifecycle_config.initializer.command; Supported runtime set to python3.12, custom.debian11, custom.debian12. ([#9002](https://github.com/aliyun/terraform-provider-alicloud/issues/9002))
- resource/alicloud_emrv2_cluster: Optimize the emr cluster bootstrap scripts management. ([#9006](https://github.com/aliyun/terraform-provider-alicloud/issues/9006))
- resource/alicloud_fcv3_trigger: Optimize creating oss trigger. ([#9007](https://github.com/aliyun/terraform-provider-alicloud/issues/9007))
- resource/alicloud_message_service_service: Support repeated creation without error. ([#9012](https://github.com/aliyun/terraform-provider-alicloud/issues/9012))
- data-source/alicloud_alikafka_sasl_users: Refactored the data source alicloud_alikafka_sasl_users; Added the field users.id, users.type. ([#8979](https://github.com/aliyun/terraform-provider-alicloud/issues/8979))
- docs: Improved the document message_service_subscription. ([#8976](https://github.com/aliyun/terraform-provider-alicloud/issues/8976))
- docs: Deprecated resource log_etl. ([#8989](https://github.com/aliyun/terraform-provider-alicloud/issues/8989))
- docs: improve example for alicloud_fc_function. ([#9001](https://github.com/aliyun/terraform-provider-alicloud/issues/9001))
- docs: Improved the document index. ([#9009](https://github.com/aliyun/terraform-provider-alicloud/issues/9009))
- docs: Improved the document update version. ([#9010](https://github.com/aliyun/terraform-provider-alicloud/issues/9010))
- docs: Improves description for message_service_service. ([#9013](https://github.com/aliyun/terraform-provider-alicloud/issues/9013))

BUG FIXES:

- resource/alicloud_alikafka_instance: Fixed the import error caused by field config. ([#8940](https://github.com/aliyun/terraform-provider-alicloud/issues/8940))
- resource/alicloud_ess_scaling_configuration: fix spot_duration set zero invalid. ([#8966](https://github.com/aliyun/terraform-provider-alicloud/issues/8966))
- resource/alicloud_alb_load_balancer: Fixed bug while modify zone_mappings.intranet_address not effective. ([#8984](https://github.com/aliyun/terraform-provider-alicloud/issues/8984))
- resource/alicloud_oss_bucket_https_config: Fixed bug while create without tls_versions. ([#8992](https://github.com/aliyun/terraform-provider-alicloud/issues/8992))
- resource/alicloud_ram_role: Fixed the read error in field assume_role_policy_document. ([#8999](https://github.com/aliyun/terraform-provider-alicloud/issues/8999))
- resource/alicloud_wafv3_defense_rule: Fixed bug while create with rule_status valued 0. ([#9005](https://github.com/aliyun/terraform-provider-alicloud/issues/9005))

## 1.259.0 (September 08, 2025)

- **New Resource:** `alicloud_dms_enterprise_workspace` ([#8918](https://github.com/aliyun/terraform-provider-alicloud/issues/8918))
- **New Resource:** `alicloud_cloud_sso_delegate_account` ([#8922](https://github.com/aliyun/terraform-provider-alicloud/issues/8922))
- **New Resource:** `alicloud_sls_logtail_config` ([#8952](https://github.com/aliyun/terraform-provider-alicloud/issues/8952))
- **New Resource:** `alicloud_sls_machine_group` ([#8963](https://github.com/aliyun/terraform-provider-alicloud/issues/8963))
- **New Resource:** `alicloud_resource_manager_message_contact` ([#8965](https://github.com/aliyun/terraform-provider-alicloud/issues/8965))
- **New Resource:** `alicloud_esa_kv_account` ([#8967](https://github.com/aliyun/terraform-provider-alicloud/issues/8967))
- **New Resource:** `alicloud_esa_routine_related_record` ([#8968](https://github.com/aliyun/terraform-provider-alicloud/issues/8968))
- **New Resource:** `alicloud_esa_url_observation` ([#8969](https://github.com/aliyun/terraform-provider-alicloud/issues/8969))
- **New Data Source:** `alicloud_sls_logtail_configs` ([#8952](https://github.com/aliyun/terraform-provider-alicloud/issues/8952))
- **New Data Source:** `alicloud_sls_machine_groups` ([#8963](https://github.com/aliyun/terraform-provider-alicloud/issues/8963))

ENHANCEMENTS:

- client: Fixes the credential bug when using CloudSSO profile. ([#8919](https://github.com/aliyun/terraform-provider-alicloud/issues/8919))
- resource/alicloud_ddosbgp_instance: Refactored the resource alicloud_ddosbgp_instance; Added the field instance_name, resource_group_id, tags, status; Deprecated the field name. ([#8920](https://github.com/aliyun/terraform-provider-alicloud/issues/8920))
- resource/alicloud_hologram_instance: Refactored the resource alicloud_hologram_instance; Added the field region_id; Supported instance_type set to Serverless. ([#8921](https://github.com/aliyun/terraform-provider-alicloud/issues/8921))
- resource/alicloud_resource_manager_resource_directory: Add new attribute member_account_display_name_sync_status. ([#8925](https://github.com/aliyun/terraform-provider-alicloud/issues/8925))
- resource/alicloud_esa_record: Added retry strategy for error code Site.ServiceBusy, TooManyRequests. ([#8928](https://github.com/aliyun/terraform-provider-alicloud/issues/8928))
- resource/alicloud_resource_manager_account: Added retry strategy for error code ConcurrentCallNotSupported; resource/alicloud_resource_manager_delegated_administrator: Added retry strategy for error code ConcurrentCallNotSupported. ([#8930](https://github.com/aliyun/terraform-provider-alicloud/issues/8930))
- resource/alicloud_nlb_server_group_server_attachment: Add retry codes. ([#8931](https://github.com/aliyun/terraform-provider-alicloud/issues/8931))
- resource/alicloud_click_house_db_cluster: add support for cluster version 25.3. ([#8934](https://github.com/aliyun/terraform-provider-alicloud/issues/8934))
- resource/alicloud_amqp_virtual_host: Refactored the resource alicloud_amqp_virtual_host; Added expected error code InstanceNotExist, InstanceIdNotExist. ([#8938](https://github.com/aliyun/terraform-provider-alicloud/issues/8938))
- resource/alicloud_mongodb_sharding_instance: Added the field backup_retention_period, enable_backup_log, log_backup_retention_period, ssl_action, maintain_start_time, maintain_end_time, ssl_status. ([#8941](https://github.com/aliyun/terraform-provider-alicloud/issues/8941))
- resource/alicloud_kms_instance: Added the field tags. ([#8943](https://github.com/aliyun/terraform-provider-alicloud/issues/8943))
- resource/alicloud_cs_kubernetes_node_pool: add Custom image_type. ([#8946](https://github.com/aliyun/terraform-provider-alicloud/issues/8946))
- resource/alicloud_eflo_node: Add new attribute install_pai. ([#8949](https://github.com/aliyun/terraform-provider-alicloud/issues/8949))
- resource/alicloud_resource_manager_folder: Refactored the resource alicloud_resource_manager_folder; Added the field tags, create_time. ([#8950](https://github.com/aliyun/terraform-provider-alicloud/issues/8950))
- resource/alicloud_resource_manager_delegated_administrator: Refactored the resource alicloud_resource_manager_delegated_administrator; Added retry strategy for error code RegisterDelegatedAdministrator. ([#8951](https://github.com/aliyun/terraform-provider-alicloud/issues/8951))
- resource/alicloud_resource_manager_shared_target: Refactored the resource alicloud_resource_manager_shared_target; Added the field create_time. ([#8953](https://github.com/aliyun/terraform-provider-alicloud/issues/8953))
- resource/alicloud_resource_manager_shared_resource: Refactored the resource alicloud_resource_manager_shared_resource; Added the field create_time. ([#8955](https://github.com/aliyun/terraform-provider-alicloud/issues/8955))
- resource/alicloud_resource_manager_delegated_administrator: Removed retry strategy for error code RegisterDelegatedAdministrator. ([#8957](https://github.com/aliyun/terraform-provider-alicloud/issues/8957))
- resource/alicloud_ddosbgp_ip: Refactored the resource alicloud_ddosbgp_ip; Deprecated the field resource_group_id. ([#8961](https://github.com/aliyun/terraform-provider-alicloud/issues/8961))
- resource/alicloud_message_service_subscription: add attribute sts_role_arn. ([#8975](https://github.com/aliyun/terraform-provider-alicloud/issues/8975))
- data-source/alicloud_resource_manager_accounts: Added the field tags; Improved alicloud_resource_manager_accounts testcase and document. ([#8923](https://github.com/aliyun/terraform-provider-alicloud/issues/8923))
- docs: Improves document for vpc_dhcp_options_set, havip_attachment, network_acl, etc. ([#8929](https://github.com/aliyun/terraform-provider-alicloud/issues/8929))
- docs: Improves description for nlb_server_group. ([#8932](https://github.com/aliyun/terraform-provider-alicloud/issues/8932))
- docs: switch the official website reference for fc_service. ([#8935](https://github.com/aliyun/terraform-provider-alicloud/issues/8935))
- docs: Deprecated resource log_oss_export. ([#8945](https://github.com/aliyun/terraform-provider-alicloud/issues/8945))
- docs: Improves description for privatelink_vpc_endpoint. ([#8970](https://github.com/aliyun/terraform-provider-alicloud/issues/8970))

BUG FIXES:

- resource/alicloud_polardb_cluster: fix ip array diff crash issue. ([#8876](https://github.com/aliyun/terraform-provider-alicloud/issues/8876))
- resource/alicloud_alb_server_group: Fixed the diff error caused by setting server_group_type to Fc. ([#8924](https://github.com/aliyun/terraform-provider-alicloud/issues/8924))
- data-source/alicloud_amqp_instances: Fixed the read error. ([#8936](https://github.com/aliyun/terraform-provider-alicloud/issues/8936))

## 1.258.0 (August 15, 2025)

- **New Resource:** `alicloud_eflo_er` ([#8906](https://github.com/aliyun/terraform-provider-alicloud/issues/8906))
- **New Data Source:** `alicloud_arms_environments` ([#8900](https://github.com/aliyun/terraform-provider-alicloud/issues/8900))
- **New Data Source:** `alicloud_arms_env_pod_monitors` ([#8904](https://github.com/aliyun/terraform-provider-alicloud/issues/8904))
- **New Data Source:** `alicloud_arms_env_service_monitors` ([#8908](https://github.com/aliyun/terraform-provider-alicloud/issues/8908))
- **New Data Source:** `alicloud_arms_env_custom_jobs` ([#8909](https://github.com/aliyun/terraform-provider-alicloud/issues/8909))
- **New Data Source:** `alicloud_arms_env_features` ([#8910](https://github.com/aliyun/terraform-provider-alicloud/issues/8910))
- **New Data Source:** `alicloud_arms_addon_releases` ([#8911](https://github.com/aliyun/terraform-provider-alicloud/issues/8911))
- **New Data Source:** `alicloud_sls_etls` ([#8913](https://github.com/aliyun/terraform-provider-alicloud/issues/8913))


ENHANCEMENTS:

- resource/alicloud_db_instance: optimize_optimized_writes. ([#8868](https://github.com/aliyun/terraform-provider-alicloud/issues/8868))
- resource/alicloud_mongodb_sharding_instance: Added the field global_security_group_list. ([#8886](https://github.com/aliyun/terraform-provider-alicloud/issues/8886))
- resource/alicloud_rds_clone_db_instance: db_instance_storage_type insert general_essd. ([#8898](https://github.com/aliyun/terraform-provider-alicloud/issues/8898))
- resource/alicloud_eflo_node_group_attachment: Optimize the page turning logic of the DescribeEfloNodeGroupAttachment; testcase: Improves test for eflo_node_group_attachment. ([#8903](https://github.com/aliyun/terraform-provider-alicloud/issues/8903))
- resource/alicloud_common_bandwidth_package: improve code implementation and document. ([#8914](https://github.com/aliyun/terraform-provider-alicloud/issues/8914))
- data-source/alicloud_db_instance_classes: insert general_essd to db_instance_storage_type. ([#8899](https://github.com/aliyun/terraform-provider-alicloud/issues/8899))
- testcase: remove time.Sleep for db_instance. ([#8902](https://github.com/aliyun/terraform-provider-alicloud/issues/8902))

BUG FIXES:

- data-source/alicloud_ram_policy_document: Fixed the panic error caused by action, resource, values; Improved the common function getOneStringOrAllStringSlice. ([#8905](https://github.com/aliyun/terraform-provider-alicloud/issues/8905))

## 1.257.0 (August 8, 2025)

- **New Resource:** `alicloud_mongodb_global_security_ip_group` ([#8879](https://github.com/aliyun/terraform-provider-alicloud/issues/8879))
- **New Resource:** `alicloud_threat_detection_attack_path_sensitive_asset_config` ([#8883](https://github.com/aliyun/terraform-provider-alicloud/issues/8883))
- **New Resource:** `alicloud_wafv3_defense_rule` ([#8885](https://github.com/aliyun/terraform-provider-alicloud/issues/8885))
- **New Resource:** `alicloud_ssl_certificates_service_pca_certificate` ([#8896](https://github.com/aliyun/terraform-provider-alicloud/issues/8896))

ENHANCEMENTS:

- resource/alicloud_cs_autoscaling_config: Add new attibute priorities. ([#8859](https://github.com/aliyun/terraform-provider-alicloud/issues/8859))
- resource/alicloud_wafv3_domain: Added the field xff_proto; Improved alicloud_wafv3_domain testcase. ([#8874](https://github.com/aliyun/terraform-provider-alicloud/issues/8874))
- resource/alicloud_wafv3_defense_template: Add new attribute resources. ([#8880](https://github.com/aliyun/terraform-provider-alicloud/issues/8880))
- resource/alicloud_wafv3_domain: Add new attribute domain_id. ([#8881](https://github.com/aliyun/terraform-provider-alicloud/issues/8881))
- resource/alicloud_mse_cluster: add resource version upgrade capability. ([#8882](https://github.com/aliyun/terraform-provider-alicloud/issues/8882))
- resource/alicloud_wafv3_domain: add Computed label for backup_backends. ([#8885](https://github.com/aliyun/terraform-provider-alicloud/issues/8885))
- resource/alicloud_mongodb_instance: Added the field global_security_group_list. ([#8889](https://github.com/aliyun/terraform-provider-alicloud/issues/8889))
- resource/alicloud_kms_instance: Added the field renewal_period_unit; Supported for new action SetRenewal, QueryAvailableInstances. ([#8890](https://github.com/aliyun/terraform-provider-alicloud/issues/8890))
- resource/alicloud_wafv3_domain: Optimized code implementation. ([#8891](https://github.com/aliyun/terraform-provider-alicloud/issues/8891))
- resource/alicloud_privatelink_vpc_endpoint_service: Support configure address_ip_version while creating vpc_endpoint_service. ([#8892](https://github.com/aliyun/terraform-provider-alicloud/issues/8892))
- resource/alicloud_ros_stack_group: Add new attribute auto_deployment, capabilities, tags, template_id. ([#8893](https://github.com/aliyun/terraform-provider-alicloud/issues/8893))
- resource/alicloud_eflo_node_group_attachment: Improves wait function while task failed. ([#8897](https://github.com/aliyun/terraform-provider-alicloud/issues/8897))
- testcase: Improved alicloud_cloud_monitor_service_metric_alarm_rules testcase. ([#8884](https://github.com/aliyun/terraform-provider-alicloud/issues/8884))

## 1.256.0 (August 1, 2025)

- **New Resource:** `alicloud_esa_site_origin_client_certificate` ([#8862](https://github.com/aliyun/terraform-provider-alicloud/issues/8862))
- **New Resource:** `alicloud_star_rocks_instance` ([#8863](https://github.com/aliyun/terraform-provider-alicloud/issues/8863))
- **New Resource:** `alicloud_esa_origin_ca_certificate` ([#8864](https://github.com/aliyun/terraform-provider-alicloud/issues/8864))
- **New Resource:** `alicloud_esa_origin_protection` ([#8867](https://github.com/aliyun/terraform-provider-alicloud/issues/8867))
- **New Data Source:** `alicloud_cloud_monitor_service_metric_alarm_rules` ([#8870](https://github.com/aliyun/terraform-provider-alicloud/issues/8870))

ENHANCEMENTS:

- provider: supports to get CloudSSO credential from profile setting. ([#8878](https://github.com/aliyun/terraform-provider-alicloud/issues/8878))
- resource/alicloud_actiontrail_trail: Refactored the resource alicloud_actiontrail_trail; Added the field max_compute_project_arn, max_compute_write_role_arn, create_time, region_id. ([#8855](https://github.com/aliyun/terraform-provider-alicloud/issues/8855))
- resource/alicloud_nas_access_group: Added the field region_id; Added retry strategy for error code OperationDenied.InvalidState. ([#8857](https://github.com/aliyun/terraform-provider-alicloud/issues/8857))
- resource/alicloud_nas_access_rule: Added the field region_id; Added retry strategy for error code OperationDenied.InvalidState. ([#8871](https://github.com/aliyun/terraform-provider-alicloud/issues/8871))
- resource/alicloud_fcv3_function: add new attribute instance_isolation_mode, session_affinity and session_affinity_config. ([#8872](https://github.com/aliyun/terraform-provider-alicloud/issues/8872))
- resource/alicloud_instance: Fixes the InvalidParameter error when invoking DescribeInstanceAutoRenewAttribute after the instance is running. ([#8875](https://github.com/aliyun/terraform-provider-alicloud/issues/8875))
- resource/alicloud_cen_instance_grant: improve cen_owner_id set. ([#8877](https://github.com/aliyun/terraform-provider-alicloud/issues/8877))
- docs: Imporves description for maxcompute_service. ([#8854](https://github.com/aliyun/terraform-provider-alicloud/issues/8854))
- docs: Improves example for alicloud_kms_aliases. ([#8860](https://github.com/aliyun/terraform-provider-alicloud/issues/8860))
- docs: Improves description for cloud_storage_gateway_gateway. ([#8861](https://github.com/aliyun/terraform-provider-alicloud/issues/8861))
- docs: Improves example for adb_account. ([#8869](https://github.com/aliyun/terraform-provider-alicloud/issues/8869))

BUG FIXES:

- resource/alicloud_eflo_node_group_attachment: fix attribute login_password. ([#8856](https://github.com/aliyun/terraform-provider-alicloud/issues/8856))

## 1.255.0 (July 29, 2025)

- **New Resource:** `alicloud_message_service_event_rule` ([#8771](https://github.com/aliyun/terraform-provider-alicloud/issues/8771))
- **New Resource:** `alicloud_eflo_node_group_attachment` ([#8848](https://github.com/aliyun/terraform-provider-alicloud/issues/8848))
- **New Resource:** `alicloud_actiontrail_advanced_query_template` ([#8850](https://github.com/aliyun/terraform-provider-alicloud/issues/8850))
- **New Resource:** `alicloud_esa_origin_client_certificate` ([#8851](https://github.com/aliyun/terraform-provider-alicloud/issues/8851))

ENHANCEMENTS:

- resource/alicloud_cs_managed_kubernetes: support auto_mode. ([#8828](https://github.com/aliyun/terraform-provider-alicloud/issues/8828))
- resource/alicloud_route_entry: Improved retry strategy. ([#8842](https://github.com/aliyun/terraform-provider-alicloud/issues/8842))
- resource/alicloud_vpc_route_entry: Added retry strategy for error code IncorrectStatus.RouterInterface, IncorrectStatus.PrefixList. ([#8843](https://github.com/aliyun/terraform-provider-alicloud/issues/8843))
- resource/alicloud_threat_detection_anti_brute_force_rule: Added the field protocol_type; Improved alicloud_threat_detection_anti_brute_force_rule testcase. ([#8844](https://github.com/aliyun/terraform-provider-alicloud/issues/8844))
- resource/alicloud_threat_detection_image_event_operation: Added the field note, source; Removed the ForceNew for field conditions; Improved alicloud_threat_detection_image_event_operation testcase. ([#8846](https://github.com/aliyun/terraform-provider-alicloud/issues/8846))
- resource/alicloud_threat_detection_oss_scan_config: Added the field decompress_max_file_count, decompress_max_layer, decryption_list, last_modified_start_time; Improved alicloud_threat_detection_oss_scan_config testcase. ([#8847](https://github.com/aliyun/terraform-provider-alicloud/issues/8847))
- resource/alicloud_dts_synchronization_job: improve ValidateFunc for source_endpoint_instance_type and destination_endpoint_instance_type. ([#8849](https://github.com/aliyun/terraform-provider-alicloud/issues/8849))
- resource/alicloud_fcv3_function: add new attribute invocation_restriction; resource/alicloud_fcv3_function_version: add new attribute version_id. ([#8853](https://github.com/aliyun/terraform-provider-alicloud/issues/8853))

BUG FIXES:

- resource/alicloud_polardb_endpoint: fix for net_type field logic; resource/alicloud_polardb_cluster_endpoint: fix for net_type field logic; resource/alicloud_polardb_primary_endpoint: fix for net_type field logic; resource/alicloud_polardb_cluster: support steadyServerless for PostgreSQL/Oracle 14, support UpgradeFromPolarDB, fix unexpected diff caused by operation parameters. ([#8762](https://github.com/aliyun/terraform-provider-alicloud/issues/8762))
- data-source/alicloud_instance_types: Fixed the endless loop error caused by setting sorted_by to Price. ([#8841](https://github.com/aliyun/terraform-provider-alicloud/issues/8841))

## 1.254.0 (July 18, 2025)

- **New Resource:** `alicloud_rds_whitelist_template` ([#8820](https://github.com/aliyun/terraform-provider-alicloud/issues/8820))

ENHANCEMENTS:

- client: Supported proxy for old clients. ([#8823](https://github.com/aliyun/terraform-provider-alicloud/issues/8823))
- resource/alicloud_cloud_sso_user_attachment: Refactored the resource alicloud_cloud_sso_user_attachment. ([#8819](https://github.com/aliyun/terraform-provider-alicloud/issues/8819))
- resource/alicloud_cen_transit_router: Added retry strategy for error code; Improved alicloud_cen_transit_router testcase and document. ([#8824](https://github.com/aliyun/terraform-provider-alicloud/issues/8824))
- resource/alicloud_cloud_sso_access_assignment: Refactored the resource alicloud_cloud_sso_access_assignment; Added the field create_time. ([#8826](https://github.com/aliyun/terraform-provider-alicloud/issues/8826))
- resource/alicloud_db_instance: support cold_data_enabled. ([#8827](https://github.com/aliyun/terraform-provider-alicloud/issues/8827))
- resource/alicloud_security_group_rule: Added retry strategy. ([#8830](https://github.com/aliyun/terraform-provider-alicloud/issues/8830))
- resource/alicloud_nas_access_point: Refactored the resource alicloud_nas_access_point; Added the field region_id. ([#8833](https://github.com/aliyun/terraform-provider-alicloud/issues/8833))
- resource/alicloud_ecs_launch_template: Added the field image_options. ([#8834](https://github.com/aliyun/terraform-provider-alicloud/issues/8834))
- data-source/alicloud_ecs_snapshots: Added retry strategy. ([#8831](https://github.com/aliyun/terraform-provider-alicloud/issues/8831))
- resource/alicloud_db_instance: support template_id_list. ([#8835](https://github.com/aliyun/terraform-provider-alicloud/issues/8835))
- resource/alicloud_dts_synchronization_instance: support more values for instance_class enum. ([#8839](https://github.com/aliyun/terraform-provider-alicloud/issues/8839))
- docs: Imporves description for wafv3_instance. ([#8829](https://github.com/aliyun/terraform-provider-alicloud/issues/8829))
- testcase: Improves test for common utils. ([#8816](https://github.com/aliyun/terraform-provider-alicloud/issues/8816))
- testcase: Improves test for common utils. ([#8821](https://github.com/aliyun/terraform-provider-alicloud/issues/8821))
- testcase: Improved alicloud_ga_acl testcase. ([#8825](https://github.com/aliyun/terraform-provider-alicloud/issues/8825))

BUG FIXES:

- resource/alicloud_instance: Fixed the diff error caused by field deletion_protection. ([#8817](https://github.com/aliyun/terraform-provider-alicloud/issues/8817))
- resource/alicloud_cs_kubernetes: ignore system tags, fix panic when updating name. ([#8818](https://github.com/aliyun/terraform-provider-alicloud/issues/8818))
- resource/alicloud_ga_acl_entry_attachment: Fixed the parse error caused by entry. ([#8832](https://github.com/aliyun/terraform-provider-alicloud/issues/8832))
- resource/alicloud_vpc: fix bug while create vpc with system_route_table_route_propagation_enable valued true. ([#8836](https://github.com/aliyun/terraform-provider-alicloud/issues/8836))

## 1.253.0 (July 4, 2025)

- **New Resource:** `alicloud_threat_detection_cycle_task` ([#8792](https://github.com/aliyun/terraform-provider-alicloud/issues/8792))
- **New Resource:** `alicloud_cloud_firewall_policy_advanced_config` ([#8797](https://github.com/aliyun/terraform-provider-alicloud/issues/8797))
- **New Resource:** `alicloud_esa_version` ([#8812](https://github.com/aliyun/terraform-provider-alicloud/issues/8812))
- **New Resource:** `alicloud_esa_custom_scene_policy` ([#8815](https://github.com/aliyun/terraform-provider-alicloud/issues/8815))
- **New Data Source:** `alicloud_hbr_udm_snapshots` ([#8796](https://github.com/aliyun/terraform-provider-alicloud/issues/8796))

ENHANCEMENTS:

- resource/alicloud_alikafka_instance: Added the field instance_type, password, serverless_config, confluent_config; Changed the field disk_type, disk_size, vswitch_id from Required to Optional. ([#8787](https://github.com/aliyun/terraform-provider-alicloud/issues/8787))
- resource/alicloud_mongodb_instance: Added the field db_instance_release_protection; Removed the ForceNew for field secondary_zone_id, hidden_zone_id. ([#8788](https://github.com/aliyun/terraform-provider-alicloud/issues/8788))
- resource/alicloud_mongodb_sharding_instance: Added the field secondary_zone_id, hidden_zone_id, snapshot_backup_type, backup_interval, db_instance_release_protection. ([#8789](https://github.com/aliyun/terraform-provider-alicloud/issues/8789))
- resource/alicloud_emrv2_cluster: Added the node_groups field private_pool_options. ([#8794](https://github.com/aliyun/terraform-provider-alicloud/issues/8794))
- resource/alicloud_esa_cache_rule: Added retry strategy for error code LockFailed. ([#8800](https://github.com/aliyun/terraform-provider-alicloud/issues/8800))
- resource/alicloud_esa_record: Added retry strategy for error code Site.ServiceBusy. ([#8801](https://github.com/aliyun/terraform-provider-alicloud/issues/8801))
- resource/alicloud_instance: Added the field private_pool_options_match_criteria, private_pool_options_id; Added retry strategy for error code InvalidOperation.Conflict. ([#8805](https://github.com/aliyun/terraform-provider-alicloud/issues/8805))
- resource/alicloud_maxcompute_project: Added the field three_tier_model, properties.enable_dr. ([#8806](https://github.com/aliyun/terraform-provider-alicloud/issues/8806))
- resource/alicloud_kms_secret: Supported secret_type set to Redis, PolarDB; Fixed the create error caused by setting secret_type to RAMCredentials. ([#8807](https://github.com/aliyun/terraform-provider-alicloud/issues/8807))
- data-source/alicloud_ecs_key_pairs: Refactored the data source alicloud_ecs_key_pairs; Improved alicloud_ecs_key_pairs testcase and document. ([#8811](https://github.com/aliyun/terraform-provider-alicloud/issues/8811))
- docs: Improved the document kms_secret. ([#8795](https://github.com/aliyun/terraform-provider-alicloud/issues/8795))
- docs: Imporves description for esa_certificate. ([#8810](https://github.com/aliyun/terraform-provider-alicloud/issues/8810))
- docs: Improved the document ecs_launch_templates. ([#8813](https://github.com/aliyun/terraform-provider-alicloud/issues/8813))
- testcase: Improves test for convertListToCommaSeparate. ([#8799](https://github.com/aliyun/terraform-provider-alicloud/issues/8799))

BUG FIXES:

- client: Fixed log endpoint invalid error. ([#8791](https://github.com/aliyun/terraform-provider-alicloud/issues/8791))
- resource/alicloud_gpdb_instance: Fixed the read error in field instance_spec. ([#8790](https://github.com/aliyun/terraform-provider-alicloud/issues/8790))

## 1.252.0 (June 19, 2025)

- **New Resource:** `alicloud_message_service_service` ([#8766](https://github.com/aliyun/terraform-provider-alicloud/issues/8766))

ENHANCEMENTS:

- resource/alicloud_cs_kubernetes_addon: upgrade addon with overwrite policy. ([#8739](https://github.com/aliyun/terraform-provider-alicloud/issues/8739))
- resource/alicloud_vswitch: improve attribute ipv6_cidr_block_mask to GetOkExists. ([#8767](https://github.com/aliyun/terraform-provider-alicloud/issues/8767))
- resource/alicloud_hbr_replication_vault: Add new attributes kms_key_id, encrypt_type. ([#8768](https://github.com/aliyun/terraform-provider-alicloud/issues/8768))
- resource/alicloud_ecs_network_interface: Added the field source_dest_check. ([#8769](https://github.com/aliyun/terraform-provider-alicloud/issues/8769))
- resource/alicloud_event_bridge_service_linked_role: Removed the product_name enums limitation; Improved alicloud_event_bridge_service_linked_role testcase and document. ([#8773](https://github.com/aliyun/terraform-provider-alicloud/issues/8773))
- resource/alicloud_ecs_launch_template: Added the field system_disk.kms_key_id, data_disks.kms_key_id. ([#8775](https://github.com/aliyun/terraform-provider-alicloud/issues/8775))
- resource/alicloud_rds_custom: Add new attribute spot_strategy, support_case, create_extra_param. ([#8779](https://github.com/aliyun/terraform-provider-alicloud/issues/8779))
- resource/alicloud_ram_role: Refactored the resource alicloud_ram_role; Added the field role_name, assume_role_policy_document, tags, create_time; Deprecated the field name, document. ([#8781](https://github.com/aliyun/terraform-provider-alicloud/issues/8781))
- resource/alicloud_cs_kubernetes_node_pool: Add new attribute eflo_node_group, type; resource/alicloud_eflo_node: Improves retry codes; resource/alicloud_eflo_node_group: Add new attribute key_pair_name, login_password. ([#8782](https://github.com/aliyun/terraform-provider-alicloud/issues/8782))
- resource/alicloud_cs_kubernetes_node_pool: Remove useless attribute eflo_node_group.eflo_region_id. ([#8785](https://github.com/aliyun/terraform-provider-alicloud/issues/8785))
- docs: Improved the document hbr. ([#8777](https://github.com/aliyun/terraform-provider-alicloud/issues/8777))
- docs: Imporves example for max_compute_project. ([#8780](https://github.com/aliyun/terraform-provider-alicloud/issues/8780))
- docs: Improved the document mns. ([#8784](https://github.com/aliyun/terraform-provider-alicloud/issues/8784))
- testcase: Improves test case for common method. ([#8770](https://github.com/aliyun/terraform-provider-alicloud/issues/8770))
- testcase: Improves test case for common method. ([#8776](https://github.com/aliyun/terraform-provider-alicloud/issues/8776))
- testcase: Improves test case for common method. ([#8778](https://github.com/aliyun/terraform-provider-alicloud/issues/8778))
- testcase: Improved alicloud_polardb_cluster testcase. ([#8783](https://github.com/aliyun/terraform-provider-alicloud/issues/8783))

BUG FIXES:

- resource/alicloud_ddoscoo_domain_resource: Fixed the update invalid error caused by cert_identifier. ([#8764](https://github.com/aliyun/terraform-provider-alicloud/issues/8764))
- resource/alicloud_dfs_vsc_mount_point: Fix bug while describe dfs_vsc_mount_point. ([#8772](https://github.com/aliyun/terraform-provider-alicloud/issues/8772))
- resource/alicloud_ga_forwarding_rule: Fixed the update error caused by rule_actions.rule_action_value. ([#8774](https://github.com/aliyun/terraform-provider-alicloud/issues/8774))
- data-source/alicloud_cen_transit_router_route_tables: Fixed transit_router_route_table_ids, transit_router_route_table_names invalid error. ([#8759](https://github.com/aliyun/terraform-provider-alicloud/issues/8759))
- data-source/alicloud_cen_transit_router_route_table_propagations: Fixed transit_router_attachment_id invalid error; Improved the document cen_transit_router_route_table_propagations. ([#8761](https://github.com/aliyun/terraform-provider-alicloud/issues/8761))
- data-source/alicloud_cdn_service: Fixed the update error caused by internet_charge_type; Improved the document cdn_service. ([#8763](https://github.com/aliyun/terraform-provider-alicloud/issues/8763))
- data-source/alicloud_cen_transit_router_vpn_attachments: Fixed name_regex, status, names invalid error; Improved alicloud_cen_transit_router_vpn_attachments testcase and document. ([#8765](https://github.com/aliyun/terraform-provider-alicloud/issues/8765))

## 1.251.0 (June 10, 2025)

- **New Resource:** `alicloud_esa_kv` ([#8743](https://github.com/aliyun/terraform-provider-alicloud/issues/8743))
- **New Resource:** `alicloud_esa_routine` ([#8751](https://github.com/aliyun/terraform-provider-alicloud/issues/8751))
- **New Resource:** `alicloud_esa_video_processing.` ([#8750](https://github.com/aliyun/terraform-provider-alicloud/issues/8750))
- **New Resource:** `alicloud_esa_routine_route` ([#8755](https://github.com/aliyun/terraform-provider-alicloud/issues/8755))

ENHANCEMENTS:

- service: Ensure DescribeRouteTableList propagates errors on API failure. ([#8747](https://github.com/aliyun/terraform-provider-alicloud/issues/8747))
- resource/alicloud_adb_lake_account: Add asynchronous state waiting during creation. ([#8758](https://github.com/aliyun/terraform-provider-alicloud/issues/8758))
- resource/alicloud_cs_kubernetes_node_pool: remove price limit suppresss func. ([#8713](https://github.com/aliyun/terraform-provider-alicloud/issues/8713))
- resource/alicloud_bastionhost_instance: Removed the ForceNew for field storage. ([#8744](https://github.com/aliyun/terraform-provider-alicloud/issues/8744))
- resource/alicloud_esa_site: Supports attributes cache_reserve_enable, cache_reserve_instance_id, case_insensitive, cross_border_optimization, development_mode etc; resource/alicloud_esa_rate_plan_instance: Fixed bug while release instance for intl account. ([#8746](https://github.com/aliyun/terraform-provider-alicloud/issues/8746))
- resource/alicloud_dfs_file_system: Fix bug while create file_system with partition_number 0; testcase: Fix cases for dfs_vsc_mount_point. ([#8756](https://github.com/aliyun/terraform-provider-alicloud/issues/8756))

BUG FIXES:

- data-source/alicloud_instance_types: Fixed the panic error caused by setting sorted_by to Price. ([#8745](https://github.com/aliyun/terraform-provider-alicloud/issues/8745))

## 1.250.0 (May 29, 2025)

- **New Resource:** `alicloud_pai_workspace_user_config` ([#8711](https://github.com/aliyun/terraform-provider-alicloud/issues/8711))
- **New Resource:** `alicloud_ecs_ram_role_attachment` ([#8720](https://github.com/aliyun/terraform-provider-alicloud/issues/8720))
- **New Resource:** `alicloud_rds_db_proxy_public` ([#8723](https://github.com/aliyun/terraform-provider-alicloud/issues/8723))
- **New Resource:** `alicloud_eflo_vsc` ([#8733](https://github.com/aliyun/terraform-provider-alicloud/issues/8733))
- **New Resource:** `alicloud_lindorm_public_network` ([#8737](https://github.com/aliyun/terraform-provider-alicloud/issues/8737))
- **New Data Source:** `alicloud_fcv3_triggers` ([#8724](https://github.com/aliyun/terraform-provider-alicloud/issues/8724))
- **New Data Source:** `alicloud_sls_alerts` ([#8740](https://github.com/aliyun/terraform-provider-alicloud/issues/8740))

ENHANCEMENTS:

- client: Improved the old client of alidns. ([#8717](https://github.com/aliyun/terraform-provider-alicloud/issues/8717))
- resource/alicloud_elasticsearch_instance: bugfix the API setRenewalInstance. ([#8687](https://github.com/aliyun/terraform-provider-alicloud/issues/8687))
- resource/alicloud_instance: Added the field system_disk_provisioned_iops, system_disk_bursting_enabled, data_disks.provisioned_iops, data_disks.bursting_enabled. ([#8719](https://github.com/aliyun/terraform-provider-alicloud/issues/8719))
- resource/alicloud_alb_listener: improves idle_timeout validation func. ([#8721](https://github.com/aliyun/terraform-provider-alicloud/issues/8721))
- resource/alicloud_cs_managed_kubernetes: support profile; fix certificate_authority set; data-source/alicloud_cs_kubernetes_version: support Acs profile. ([#8722](https://github.com/aliyun/terraform-provider-alicloud/issues/8722))
- resource/alicloud_cs_autoscaling_config: add read from addon api. ([#8727](https://github.com/aliyun/terraform-provider-alicloud/issues/8727))
- resource/alicloud_cs_managed_kubernetes: support audit_log_config. ([#8732](https://github.com/aliyun/terraform-provider-alicloud/issues/8732))
- resource/alicloud_cs_managed_kubernetes: support audit_log_config. ([#8741](https://github.com/aliyun/terraform-provider-alicloud/issues/8741))
- data-source/alicloud_pvtz_zones: Added retry strategy; Improved alicloud_pvtz_zones testcase and document. ([#8695](https://github.com/aliyun/terraform-provider-alicloud/issues/8695))
- data-source/alicloud_ess_scaling_rules: add attribute of metric_type, estimated_instance_warmup, scale_in_evaluation_count, scale_out_evaluation_count, disable_scale_in, hybrid_monitor_namespace, hybrid_metrics and step_adjustment. ([#8699](https://github.com/aliyun/terraform-provider-alicloud/issues/8699))
- data-source/alicloud_pvtz_zone_records: Improved retry strategy; Improved alicloud_pvtz_zone_records testcase and document. ([#8715](https://github.com/aliyun/terraform-provider-alicloud/issues/8715))
- data-source/alicloud_oos_parameters: Improved alicloud_oos_parameters testcase and document. ([#8716](https://github.com/aliyun/terraform-provider-alicloud/issues/8716))
- data-source/alicloud_ecs_dedicated_hosts: Added the field instances. ([#8730](https://github.com/aliyun/terraform-provider-alicloud/issues/8730))
- data-source/alicloud_alb_load_balancers: Added the field zone_mappings.status, zone_mappings.load_balancer_addresses. ([#8731](https://github.com/aliyun/terraform-provider-alicloud/issues/8731))
- data-source/alicloud_instances: Added retry strategy ([#8734](https://github.com/aliyun/terraform-provider-alicloud/issues/8734))
- docs: Imporves description for ram_policy. ([#8708](https://github.com/aliyun/terraform-provider-alicloud/issues/8708))
- docs: Imporves example for max_compute_quota. ([#8736](https://github.com/aliyun/terraform-provider-alicloud/issues/8736))
- docs: Improved the document express_connect_router_vpc_association. ([#8738](https://github.com/aliyun/terraform-provider-alicloud/issues/8738))

BUG FIXES:

- client: fixes the fetching shared_credentials_file failed bug. ([#8725](https://github.com/aliyun/terraform-provider-alicloud/issues/8725))
- resource/alicloud_polardb_cluster: fix bugs for standby_az when hot_standby_cluster is off; support modify resource_group_id; support attribute serverless_rule_cpu_shrink_threshold and serverless_rule_cpu_enlarge_threshold. ([#8718](https://github.com/aliyun/terraform-provider-alicloud/issues/8718))

## 1.249.0 (May 16, 2025)

- **New Resource:** `alicloud_cloud_firewall_ips_config` ([#8403](https://github.com/aliyun/terraform-provider-alicloud/issues/8403))
- **New Resource:** `alicloud_pai_workspace_member` ([#8649](https://github.com/aliyun/terraform-provider-alicloud/issues/8649))
- **New Resource:** `alicloud_pai_workspace_model` ([#8672](https://github.com/aliyun/terraform-provider-alicloud/issues/8672))
- **New Resource:** `alicloud_pai_workspace_model_version` ([#8689](https://github.com/aliyun/terraform-provider-alicloud/issues/8689))

ENHANCEMENTS:

- resource/alicloud_cen_traffic_marking_policy: add new attribute force. ([#8645](https://github.com/aliyun/terraform-provider-alicloud/issues/8645))
- resource/alicloud_resource_manager_account: Add new attribute resell_account_type. ([#8646](https://github.com/aliyun/terraform-provider-alicloud/issues/8646))
- resource/alicloud_slb_listener: Added the field acl_ids; Deprecated the field acl_id. ([#8648](https://github.com/aliyun/terraform-provider-alicloud/issues/8648))
- resource/alicloud_kvstore_account: Added retry strategy for error code IncorrectDBInstanceState. ([#8651](https://github.com/aliyun/terraform-provider-alicloud/issues/8651))
- resource/alicloud_das_switch_das_pro: Deprecated resource alicloud_das_switch_das_pro. ([#8652](https://github.com/aliyun/terraform-provider-alicloud/issues/8652))
- resource/alicloud_ess_scaling_group: add attribute of capacity_options_price_comparison_mode. ([#8653](https://github.com/aliyun/terraform-provider-alicloud/issues/8653))
- resource/alicloud_lindorm_instance: Add new field auto_renew and auto_renew_period. ([#8654](https://github.com/aliyun/terraform-provider-alicloud/issues/8654))
- resource/alicloud_polardb_cluster: support hot_standby_cluster equal and standby_az. ([#8657](https://github.com/aliyun/terraform-provider-alicloud/issues/8657))
- resource/alicloud_api_gateway_api: Supports fc 3.0 by add attribute function_version;resource/alicloud_api_gateway_backend: Supports fc 3.0 backend_type. ([#8661](https://github.com/aliyun/terraform-provider-alicloud/issues/8661))
- resource/alicloud_route_entry: Add retry code while deleting. ([#8676](https://github.com/aliyun/terraform-provider-alicloud/issues/8676))
- resource/alicloud_ddoscoo_domain_resource: Refactored the resource alicloud_ddoscoo_domain_resource; Changed the parameter of the field cert_identifier from CertId to CertIdentifier. ([#8678](https://github.com/aliyun/terraform-provider-alicloud/issues/8678))
- resource/alicloud_vpc_ipv4_gateway: Add new attribute internet_mode. ([#8680](https://github.com/aliyun/terraform-provider-alicloud/issues/8680))
- resource/alicloud_alb_health_check_template: Support new attribute resource_group_id. ([#8681](https://github.com/aliyun/terraform-provider-alicloud/issues/8681))
- resource/alicloud_kms_instance: support modify instance name and fix bug while delete Subscription instance. ([#8686](https://github.com/aliyun/terraform-provider-alicloud/issues/8686))
- resource/alicloud_adb_account: improve WaitForAdbAccount func. ([#8690](https://github.com/aliyun/terraform-provider-alicloud/issues/8690))
- resource/alicloud_amqp_exchange: Add new attribtue x_delayed_type and supports more exchange_type. ([#8697](https://github.com/aliyun/terraform-provider-alicloud/issues/8697))
- resource/alicloud_ecs_network_interface: Fixed the diff error caused by field security_group_ids, security_groups. ([#8705](https://github.com/aliyun/terraform-provider-alicloud/issues/8705))
- resource/alicloud_max_compute_quota: Refactored the resource max_compute_quota. ([#8706](https://github.com/aliyun/terraform-provider-alicloud/issues/8706))
- resource/alicloud_cs_kubernetes_node_pool: Fix bug while set spot_price_limit to empty list. ([#8707](https://github.com/aliyun/terraform-provider-alicloud/issues/8707))
- data-source/alicloud_wafv3_domains: add new attribute cname. ([#8704](https://github.com/aliyun/terraform-provider-alicloud/issues/8704))
- data-source/alicloud_threat_detection_assets: Adds more attributes for instance and cluster. ([#8647](https://github.com/aliyun/terraform-provider-alicloud/issues/8647))
- data-source/alicloud_ess_scaling_groups: add attribute of capacity_options_on_demand_base_capacity,capacity_options_on_demand_percentage_above_base_capacity,capacity_options_compensate_with_on_demand,capacity_options_spot_auto_replace_on_demand,compensate_with_on_demand and launch_template_override. ([#8659](https://github.com/aliyun/terraform-provider-alicloud/issues/8659))
- docs: Improved the document cr_ee_instance example. ([#8650](https://github.com/aliyun/terraform-provider-alicloud/issues/8650))
- docs: Fixed APIG, Ack One, Actiontrail, AliKafka, Alidns, Aligreen, ADB, GPDB, DdosBgp, DdosCoo invalid links. ([#8655](https://github.com/aliyun/terraform-provider-alicloud/issues/8655))
- docs: Fixed Eipanycast, Api Gateway, ALB, ARMS, DFS, CDDC, VOD, Auto Scaling, Bastion Host, CDN invalid links. ([#8656](https://github.com/aliyun/terraform-provider-alicloud/issues/8656))
- docs: Fixed Cassandra, Chatbot, SLB, Click House, BPStudio, Config, Cloud Control, CEN, Cloud Firewall, Cloud Monitor Service, Cloud Phone, Cloud SSO invalid links. ([#8664](https://github.com/aliyun/terraform-provider-alicloud/issues/8664))
- docs: Fixed Cloud Storage Gateway, Compute Nest, CR, ACK, DCDN, DMS Enterprise, DTS, Data Works, DBS, DBFS, Ddos Basic, DRDS, EMR, ECS, EDAS, CBWP, ENS, ESA, Eflo, EAIS invalid links. ([#8665](https://github.com/aliyun/terraform-provider-alicloud/issues/8665))
- docs: Fixed EBS, ECP, ECI, ECD, Ehpc, EIP, Elasticsearch, Event Bridge, Express Connect, Express Connect Router, NAS, FC, FCV3, GWLB, GA, Governance, Graph Database, HBase, Hologram, HBR invalid links. ([#8666](https://github.com/aliyun/terraform-provider-alicloud/issues/8666))
- docs: Fixed IMS, KMS, Lindorm, Live, SLS, Max Compute, Message Service, MSE, MongoDB, NAT Gateway, NLB, OSS, Ocean Base, OOS, PAI, PolarDB, Private Link, Private Zone, Quotas, RAM invalid links. ([#8667](https://github.com/aliyun/terraform-provider-alicloud/issues/8667))
- docs: Fixed RDS, ROS, AMQP, Realtime Compute, Resource Manager, RocketMQ, Ons, SCDN, Schedulerx, Security Center, SelectDB, SAE, FnF, Service Catalog, Service Mesh, SMS, Simple Application Server, Smartag, TAG, OTS invalid links. ([#8669](https://github.com/aliyun/terraform-provider-alicloud/issues/8669))
- docs: Fixed KVStore, Threat Detection, TSDB, VPC, VPN Gateway, Vpc Ipam, WAF invalid links. ([#8670](https://github.com/aliyun/terraform-provider-alicloud/issues/8670))
- docs: improve examples for dataworks. ([#8677](https://github.com/aliyun/terraform-provider-alicloud/issues/8677))
- docs: Imporves description for threat_detection_instance. ([#8682](https://github.com/aliyun/terraform-provider-alicloud/issues/8682))
- docs: improve examples for ecs. ([#8683](https://github.com/aliyun/terraform-provider-alicloud/issues/8683))
- docs: Imporves description for common_bandwidth_package. ([#8684](https://github.com/aliyun/terraform-provider-alicloud/issues/8684))
- docs: Deprecated resource hbr_nas_backup_plan, hbr_oss_backup_plan, hbr_ots_backup_plan, hbr_ecs_backup_plan, hbr_server_backup_plan. ([#8685](https://github.com/aliyun/terraform-provider-alicloud/issues/8685))
- docs: improve examples for esa. ([#8688](https://github.com/aliyun/terraform-provider-alicloud/issues/8688))
- docs/alicloud_alb_load_balancer: Improves the resource examples. ([#8692](https://github.com/aliyun/terraform-provider-alicloud/issues/8692))
- docs: Imporves description for kvstore_instance. ([#8703](https://github.com/aliyun/terraform-provider-alicloud/issues/8703))

## 1.248.0 (April 18, 2025)

- **New Resource:** `alicloud_mongodb_public_network_address` ([#8590](https://github.com/aliyun/terraform-provider-alicloud/issues/8590))
- **New Resource:** `alicloud_mongodb_replica_set_role` ([#8590](https://github.com/aliyun/terraform-provider-alicloud/issues/8590))
- **New Resource:** `alicloud_sls_etl` ([#8593](https://github.com/aliyun/terraform-provider-alicloud/issues/8593))
- **New Resource:** `alicloud_esa_scheduled_preload_job` ([#8605](https://github.com/aliyun/terraform-provider-alicloud/issues/8605))
- **New Resource:** `alicloud_esa_scheduled_preload_execution` ([#8605](https://github.com/aliyun/terraform-provider-alicloud/issues/8605))
- **New Resource:** `alicloud_eflo_experiment_plan_template` ([#8610](https://github.com/aliyun/terraform-provider-alicloud/issues/8610))
- **New Resource:** `alicloud_eflo_resource` ([#8622](https://github.com/aliyun/terraform-provider-alicloud/issues/8622))
- **New Resource:** `alicloud_pai_flow_pipeline` ([#8631](https://github.com/aliyun/terraform-provider-alicloud/issues/8631))
- **New Resource:** `alicloud_eflo_experiment_plan` ([#8638](https://github.com/aliyun/terraform-provider-alicloud/issues/8638))
- **New Data Source:** `alicloud_ram_role_policy_attachments` ([#8624](https://github.com/aliyun/terraform-provider-alicloud/issues/8624))
- **New Data Source:** `alicloud_ims_oidc_providers` ([#8628](https://github.com/aliyun/terraform-provider-alicloud/issues/8628))

ENHANCEMENTS:

- resource/alicloud_cs_edge_kubernetes: add set_certificate_authority attribute, deprecated client_cert,client_key,cluster_ca_cert,certificate_authority attribute, fix test; resource/alicloud_cs_managed_kubernetes: deprecated client_cert,client_key,cluster_ca_cert,certificate_authority attribute, fix test; resource/alicloud_cs_kubernetes: deprecated client_cert,client_key,cluster_ca_cert,certificate_authority attribute, fix test; resource/alicloud_cs_serverless_kubernetes: deprecated client_cert,client_key,cluster_ca_cert attribute, fix test; docs: deprecated client_cert,client_key,cluster_ca_cert,certificate_authority attribute. ([#8523](https://github.com/aliyun/terraform-provider-alicloud/issues/8523))
- resource/alicloud_instance: Improved the update action for field instance_charge_type, status, stopped_mode. ([#8591](https://github.com/aliyun/terraform-provider-alicloud/issues/8591))
- resource/alicloud_ens_disk: Added the field tags; Improved alicloud_ens_disk testcase. ([#8597](https://github.com/aliyun/terraform-provider-alicloud/issues/8597))
- resource/alicloud_ens_eip: Refactored the resource alicloud_ens_eip; Improved alicloud_ens_eip testcase; Fixed resource alicloud_ens_eip document error. ([#8599](https://github.com/aliyun/terraform-provider-alicloud/issues/8599))
- resource/alicloud_cloud_sso_directory: Add new attribute directory_global_access_status, login_preference, mfa_authentication_setting_info etc. ([#8601](https://github.com/aliyun/terraform-provider-alicloud/issues/8601))
- resource/alicloud_kvstore_instance: Supported instance_type set to Memcache. ([#8602](https://github.com/aliyun/terraform-provider-alicloud/issues/8602))
- resource/alicloud_selectdb_db_instance: Optimize creating 4.0.X instance. resource/alicloud_selectdb_db_cluster: fix config Optional scope bug. data-source/alicloud_selectdb_db_clusters: fix flavor bug in memory. ([#8603](https://github.com/aliyun/terraform-provider-alicloud/issues/8603))
- resource/alicloud_oss_bucket_access_monitor: add wait for status while create and update opertion; resource/alicloud_oss_bucket_cors: add wait for status while create and update opertion. ([#8607](https://github.com/aliyun/terraform-provider-alicloud/issues/8607))
- resource/alicloud_oss_bucket_https_config: add wait for status while create and update opertion. ([#8608](https://github.com/aliyun/terraform-provider-alicloud/issues/8608))
- resource/alicloud_ddoscoo_instance: Added the field tags, modify_type, status, create_time; Removed the ForceNew for field normal_bandwidth, normal_qps, product_plan, function_version. ([#8609](https://github.com/aliyun/terraform-provider-alicloud/issues/8609))
- resource/alicloud_oss_bucket_referer: add wait for status while create and update opertion; resource/alicloud_oss_bucket_logging: add wait for status while create and update opertion. ([#8612](https://github.com/aliyun/terraform-provider-alicloud/issues/8612))
- resource/alicloud_oss_bucket_server_side_encryption: add wait for status while create and update opertion. ([#8613](https://github.com/aliyun/terraform-provider-alicloud/issues/8613))
- resource/alicloud_nlb_server_group_server_attachment: Fixed the issue where the update operation accidentally set the weight to 0 when the weight is not specified. ([#8614](https://github.com/aliyun/terraform-provider-alicloud/issues/8614))
- resource/alicloud_eflo_experiment_plan_template: Added the field template_id. ([#8615](https://github.com/aliyun/terraform-provider-alicloud/issues/8615))
- resource/alicloud_vpc: add new attribute system_route_table_route_propagation_enable, force_delete. ([#8617](https://github.com/aliyun/terraform-provider-alicloud/issues/8617))
- resource/alicloud_cs_managed_kubernetes: modify Description of encryption_provider_key; resource/alicloud_cs_kubernetes: delete use encryption_provider_key; docs: modify Description of encryption_provider_key. ([#8618](https://github.com/aliyun/terraform-provider-alicloud/issues/8618))
- resource/alicloud_security_group_rule: add new attribute security_group_rule_id. ([#8619](https://github.com/aliyun/terraform-provider-alicloud/issues/8619))
- resource/alicloud_emrv2_cluster: Improves emr cluster resizing with auto scaling policies. ([#8625](https://github.com/aliyun/terraform-provider-alicloud/issues/8625))
- resource/alicloud_adb_db_cluster_lake_version: Added the field secondary_vswitch_id, secondary_zone_id. ([#8626](https://github.com/aliyun/terraform-provider-alicloud/issues/8626))
- resource/alicloud_cs_kubernetes_node_pool: Fix bug while set labels, taints to empty list. ([#8630](https://github.com/aliyun/terraform-provider-alicloud/issues/8630))
- resource/alicloud_ram_security_preference: Add new attribute allow_user_to_manage_personal_ding_talk, mfa_operation_for_login, operation_for_risk_login and verification_types. ([#8636](https://github.com/aliyun/terraform-provider-alicloud/issues/8636))
- resource/alicloud_nas_file_system: Add new attribute keytab, keytab_md5 and nfs_acl. ([#8568](https://github.com/aliyun/terraform-provider-alicloud/issues/8568))
- data-source/alicloud_cs_kubernetes_node_pools: Supports filter by node_pool_name. ([#8641](https://github.com/aliyun/terraform-provider-alicloud/issues/8641))
- docs: Fixed apig, cloud_firewall, dts, schedulerx, sae, gwlb invalid links. ([#8604](https://github.com/aliyun/terraform-provider-alicloud/issues/8604))
- docs: Improved the document instance_types. ([#8627](https://github.com/aliyun/terraform-provider-alicloud/issues/8627))
- docs: enhance the doc for mongodb_instance tde_status. ([#8632](https://github.com/aliyun/terraform-provider-alicloud/issues/8632))
- docs: Improved the document ecs. ([#8633](https://github.com/aliyun/terraform-provider-alicloud/issues/8633))
- docs: Fix expired link for rdc. ([#8634](https://github.com/aliyun/terraform-provider-alicloud/issues/8634))
- docs: Fix invalid description for rocketmq_instance. ([#8637](https://github.com/aliyun/terraform-provider-alicloud/issues/8637))
- docs: Improves description for arms_grafana_workspace. ([#8640](https://github.com/aliyun/terraform-provider-alicloud/issues/8640))
- docs: Improves example for gwlb. ([#8642](https://github.com/aliyun/terraform-provider-alicloud/issues/8642))
- docs: Imporves description for alb_server_group. ([#8643](https://github.com/aliyun/terraform-provider-alicloud/issues/8643))
- docs: Improves description for max_compute_quota. ([#8644](https://github.com/aliyun/terraform-provider-alicloud/issues/8644))
- testcase: Improves sweeper for cloudsso. ([#8600](https://github.com/aliyun/terraform-provider-alicloud/issues/8600))

BUG FIXES:

- resource/alicloud_db_instance: fix_Increase_engine_coverage. ([#8592](https://github.com/aliyun/terraform-provider-alicloud/issues/8592))
- resource/alicloud_instance: Fixed the diff error caused by field system_disk_id. ([#8620](https://github.com/aliyun/terraform-provider-alicloud/issues/8620))
- resource/alicloud_mongodb_instance: fix tde_status & add role_id. ([#8621](https://github.com/aliyun/terraform-provider-alicloud/issues/8621))

## 1.247.0 (March 31, 2025)

- **New Resource:** `alicloud_esa_cache_reserve_instance` ([#8545](https://github.com/aliyun/terraform-provider-alicloud/issues/8545))
- **New Resource:** `alicloud_esa_site_delivery_task` ([#8550](https://github.com/aliyun/terraform-provider-alicloud/issues/8550))
- **New Resource:** `alicloud_ram_password_policy` ([#8569](https://github.com/aliyun/terraform-provider-alicloud/issues/8569))
- **New Resource:** `alicloud_esa_edge_container_app` ([#8576](https://github.com/aliyun/terraform-provider-alicloud/issues/8576))
- **New Resource:** `alicloud_esa_edge_container_app_record` ([#8589](https://github.com/aliyun/terraform-provider-alicloud/issues/8589))
- **New Resource:** `alicloud_threat_detection_asset_bind` ([#8579](https://github.com/aliyun/terraform-provider-alicloud/issues/8579))
- **New Resource:** `alicloud_max_compute_quota` ([#8581](https://github.com/aliyun/terraform-provider-alicloud/issues/8581))
- **New Resource:** `alicloud_rds_custom_disk` ([#8583](https://github.com/aliyun/terraform-provider-alicloud/issues/8583))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster` ([1f639f6](https://github.com/aliyun/terraform-provider-alicloud/commit/1f639f69a9370c7536f36d9646ade6789b9731db))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster_account` ([a98e94f](https://github.com/aliyun/terraform-provider-alicloud/commit/a98e94fc31c84b25559850a85d9f08b917e6350a))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster_public_endpoint` ([8aa5a15](https://github.com/aliyun/terraform-provider-alicloud/commit/8aa5a15386bb90fa501f3a50b45ac7e4daf85c3c))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster_backup_policy` ([3ef5f4a](https://github.com/aliyun/terraform-provider-alicloud/commit/3ef5f4af583f3fa438c867a8e959fad088a4bfa0))
- **New Resource:** `alicloud_click_house_enterprise_db_cluster_security_ip` ([78638f7](https://github.com/aliyun/terraform-provider-alicloud/commit/78638f7dd2ea20a79b8d5fcf3589dd40d4987ac7))

ENHANCEMENTS:

- resource/alicloud_ram_group_policy_attachment: Improves the invkoing api method. ([#8527](https://github.com/aliyun/terraform-provider-alicloud/issues/8527))
- resource/alicloud_instance: support update for attribute 'system_disk_performance_level'. ([#8539](https://github.com/aliyun/terraform-provider-alicloud/issues/8539))
- resource/alicloud_alikafka_sasl_acl: Support new acl_resource_type. ([#8540](https://github.com/aliyun/terraform-provider-alicloud/issues/8540))
- resource/alicloud_polardb_cluster: support modify storage_type; support specify db_minor_version. ([#8547](https://github.com/aliyun/terraform-provider-alicloud/issues/8547))
- resource/alicloud_resource_manager_shared_resource: Remove enumeration check for resource_type. ([#8549](https://github.com/aliyun/terraform-provider-alicloud/issues/8549))
- resource/alicloud_cen_transit_router: Improves the invkoing api method. ([#8551](https://github.com/aliyun/terraform-provider-alicloud/issues/8551))
- resource/alicloud_cen_transit_router_cidr: Improves the invkoing api method. ([#8554](https://github.com/aliyun/terraform-provider-alicloud/issues/8554))
- resource/alicloud_rocketmq_topic: Added the field max_send_tps, region_id. ([#8555](https://github.com/aliyun/terraform-provider-alicloud/issues/8555))
- resource/alicloud_nas_mount_target: Add new attribute dual_stack. ([#8557](https://github.com/aliyun/terraform-provider-alicloud/issues/8557))
- resource/alicloud_cen_transit_router_peer_attachment: Add new attribute tags. ([#8558](https://github.com/aliyun/terraform-provider-alicloud/issues/8558))
- resource/alicloud_rocketmq_consumer_group: Added the field max_receive_tps, region_id, consume_retry_policy.dead_letter_target_topic. ([#8559](https://github.com/aliyun/terraform-provider-alicloud/issues/8559))
- resource/alicloud_cen_transit_router_route_table_association: Improves the invkoing api method. ([#8562](https://github.com/aliyun/terraform-provider-alicloud/issues/8562))
- resource/alicloud_ram_account_alias: Supports modify account_alias. ([#8567](https://github.com/aliyun/terraform-provider-alicloud/issues/8567))
- resource/alicloud_api_gateway_group: Supports enable vpc intranet domain. ([#8570](https://github.com/aliyun/terraform-provider-alicloud/issues/8570))
- resource/alicloud_ens_image: Added the target_oss_region_id. ([#8571](https://github.com/aliyun/terraform-provider-alicloud/issues/8571))
- resource/alicloud_arms_grafana_workspace: Add new attribute account_number, aliyun_lang and etc. ([#8572](https://github.com/aliyun/terraform-provider-alicloud/issues/8572))
- resource/alicloud_threat_detection_instance: add new attributes post_paid_flag and post_pay_module_switch. ([#8580](https://github.com/aliyun/terraform-provider-alicloud/issues/8580))
- resource/alicloud_cs_kubernetes_node_pool: Fix desired_size, on_demand_base_capacity, on_demand_percentage_above_base_capacity nil value update. ([#8582](https://github.com/aliyun/terraform-provider-alicloud/issues/8582))
- resource/alicloud_click_house_enterprise_db_cluster_security_ip: added diff suppress func for ip check. ([f6f5dce](https://github.com/aliyun/terraform-provider-alicloud/commit/f6f5dce03493b75ef3c60d3635eb47d5aad96076))
- docs: Improves example for esa. ([#8563](https://github.com/aliyun/terraform-provider-alicloud/issues/8563))
- docs: Fixed gpdb invalid links. ([#8564](https://github.com/aliyun/terraform-provider-alicloud/issues/8564))
- docs: Fixed data_works, oss invalid links. ([#8566](https://github.com/aliyun/terraform-provider-alicloud/issues/8566))
- docs: Fixed invalid links. ([#8573](https://github.com/aliyun/terraform-provider-alicloud/issues/8573))
- docs: Fixed redis, arms, ebs invalid links. ([#8585](https://github.com/aliyun/terraform-provider-alicloud/issues/8585))
- docs: Fixed ecp, esa, dbs, maxcompute invalid links. ([#8586](https://github.com/aliyun/terraform-provider-alicloud/issues/8586))
- docs: Improves description for ram. ([#8587](https://github.com/aliyun/terraform-provider-alicloud/issues/8587))
- docs: Fix invalid id formulated description for ram_role_policy_attachment. ([#8588](https://github.com/aliyun/terraform-provider-alicloud/issues/8588))

BUG FIXES:

- resource/alicloud_express_connect_virtual_border_router: Fixed the diff error caused by field vlan_id. ([#8544](https://github.com/aliyun/terraform-provider-alicloud/issues/8544))
- resource/alicloud_api_gateway_instance: Fixed error when ingress_vpc_id is not set. ([#8552](https://github.com/aliyun/terraform-provider-alicloud/issues/8552))

## 1.246.0 (March 21, 2025)

- **New Resource:** `alicloud_eais_client_instance_attachment` ([#8513](https://github.com/aliyun/terraform-provider-alicloud/issues/8513))
- **New Resource:** `alicloud_resource_manager_auto_grouping_rule` ([#8519](https://github.com/aliyun/terraform-provider-alicloud/issues/8519))
- **New Resource:** `alicloud_eflo_cluster` ([#8522](https://github.com/aliyun/terraform-provider-alicloud/issues/8522))
- **New Resource:** `alicloud_eflo_node` ([#8522](https://github.com/aliyun/terraform-provider-alicloud/issues/8522))
- **New Resource:** `alicloud_eflo_node_group` ([#8522](https://github.com/aliyun/terraform-provider-alicloud/issues/8522))
- **New Resource:** `alicloud_eflo_invocation` ([#8522](https://github.com/aliyun/terraform-provider-alicloud/issues/8522))
- **New Data Source:** `alicloud_cs_kubernetes_node_pools` ([#8531](https://github.com/aliyun/terraform-provider-alicloud/issues/8531))

ENHANCEMENTS:

- resource/alicloud_vpn_connection: Mark role_name as Computed; resource/alicloud_vpn_gateway_vpn_attachment: Support new attribute charge_type, resource_group_id, tunnel_options_specification and etc.; resource/alicloud_cen_transit_router_vpn_attachment: Add new attribute charge_type; data-source/alicloud_cen_transit_router_vpn_attachments: Supports output_file; data-source/alicloud_vpn_gateway_vpn_attachments: Supports tunnel_options_specification. ([#8512](https://github.com/aliyun/terraform-provider-alicloud/issues/8512))
- resource/alicloud_eais_instance: Support attribute environment_var, image and instance_name. ([#8513](https://github.com/aliyun/terraform-provider-alicloud/issues/8513))
- resource/alicloud_ram_policy: Refactored the resource alicloud_ram_policy; Added the field tags, create_time; Removed the ForceNew for field description. ([#8516](https://github.com/aliyun/terraform-provider-alicloud/issues/8516))
- resource/alicloud_api_gateway_instance: Add new attribute ingress_vpc_id, ingress_vpc_owner_id, ingress_vswitch_id; resource/alicloud_api_gateway_group: Add new attribute user_log_config. ([#8517](https://github.com/aliyun/terraform-provider-alicloud/issues/8517))
- resource/alicloud_oss_bucket: Server side encryption support SM4. ([#8521](https://github.com/aliyun/terraform-provider-alicloud/issues/8521))
- resource/alicloud_ram_access_key: Refactored the resource alicloud_ram_access_key; Added the field create_time. ([#8526](https://github.com/aliyun/terraform-provider-alicloud/issues/8526))
- resource/alicloud_cen_instance: Improves the invkoing api method. ([#8528](https://github.com/aliyun/terraform-provider-alicloud/issues/8528))
- resource/alicloud_cen_inter_region_traffic_qos_policy: Add new attribute bandwidth_guarantee_mode. ([#8529](https://github.com/aliyun/terraform-provider-alicloud/issues/8529))
- resource/alicloud_ram_user_policy_attachment: Refactored the resource alicloud_ram_user_policy_attachment. ([#8530](https://github.com/aliyun/terraform-provider-alicloud/issues/8530))
- resource/alicloud_cen_inter_region_traffic_qos_queue: Add new attribute bandwidth. ([#8532](https://github.com/aliyun/terraform-provider-alicloud/issues/8532))
- resource/alicloud_slb_server_group_server_attachment: Supported type set to eci; Improved alicloud_slb_server_group_server_attachment testcase. ([#8533](https://github.com/aliyun/terraform-provider-alicloud/issues/8533))
- resource/alicloud_eflo_node: Support tags. ([#8534](https://github.com/aliyun/terraform-provider-alicloud/issues/8534))
- resource/alicloud_cs_kubernetes_node_pool: remove ValidateFunc for on_demand_base_capacity, on_demand_percentage_above_base_capacity. ([#8536](https://github.com/aliyun/terraform-provider-alicloud/issues/8536))
- resource/alicloud_vswitch: Add retry code while deleting vswitch. ([#8541](https://github.com/aliyun/terraform-provider-alicloud/issues/8541))
- docs: Improves description for esa. ([#8537](https://github.com/aliyun/terraform-provider-alicloud/issues/8537))
- docs: Improves example for vpn_attachment. ([#8538](https://github.com/aliyun/terraform-provider-alicloud/issues/8538))

BUG FIXES:

- resource/alicloud_havip_attachment: Fix bug while havip count larger 20; testcase: Improves testcase for havip_attachment. ([#8524](https://github.com/aliyun/terraform-provider-alicloud/issues/8524))
- resource/alicloud_cs_kubernetes_node_pool: Fix bug while set desired_size, on_demand_base_capacity, on_demand_percentage_above_base_capacity zero value. ([#8525](https://github.com/aliyun/terraform-provider-alicloud/issues/8525))
- resource/alicloud_privatelink_vpc_endpoint_zone: Fix bug while missing zone_id. ([#8535](https://github.com/aliyun/terraform-provider-alicloud/issues/8535))
- data-source/alicloud_arms_prometheus: Fixed the read error in field push_gate_way_intra_url, push_gate_way_inter_url. ([#8520](https://github.com/aliyun/terraform-provider-alicloud/issues/8520))

## 1.245.0 (March 17, 2025)

- **New Resource:** `alicloud_ram_user_group_attachment` ([#8461](https://github.com/aliyun/terraform-provider-alicloud/issues/8461))
- **New Resource:** `alicloud_threat_detection_asset_selection_config` ([#8483](https://github.com/aliyun/terraform-provider-alicloud/issues/8483))
- **New Resource:** `alicloud_threat_detection_log_meta` ([#8489](https://github.com/aliyun/terraform-provider-alicloud/issues/8489))
- **New Resource:** `alicloud_vpc_route_entry` ([#8493](https://github.com/aliyun/terraform-provider-alicloud/issues/8493))
- **New Resource:** `alicloud_nlb_load_balancer_zone_shifted_attachment` ([#8498](https://github.com/aliyun/terraform-provider-alicloud/issues/8498))
- **New Resource:** `alicloud_rocketmq_account` ([#8504](https://github.com/aliyun/terraform-provider-alicloud/issues/8504))
- **New Resource:** `alicloud_rocketmq_acl` ([#8505](https://github.com/aliyun/terraform-provider-alicloud/issues/8505))
- **New Resource:** `alicloud_oss_bucket_style` ([#8510](https://github.com/aliyun/terraform-provider-alicloud/issues/8510))
- **New Data Source:** `alicloud_ram_system_policys` ([#8482](https://github.com/aliyun/terraform-provider-alicloud/issues/8482))

ENHANCEMENTS:

- provider: argument oidc_token supports environment variable ALIBABA_CLOUD_OIDC_TOKEN. ([#8443](https://github.com/aliyun/terraform-provider-alicloud/issues/8443))
- client: Improves the old client constructors and makes them support refresh credential automatically. ([#8451](https://github.com/aliyun/terraform-provider-alicloud/issues/8451))
- client: supports fetching credentials from ChainableRamRoleArn profile. ([#8486](https://github.com/aliyun/terraform-provider-alicloud/issues/8486))
- client: Fixes the sls SignatureNotMatch error when using tmp ak. ([#8515](https://github.com/aliyun/terraform-provider-alicloud/issues/8515))
- Oss: Improves the invoking api method and supports refreshing credential automatically. ([#8398](https://github.com/aliyun/terraform-provider-alicloud/issues/8398))
- Sls: Improves the invoking api method and supports refreshing credential automatically. ([#8448](https://github.com/aliyun/terraform-provider-alicloud/issues/8448))
- Quotas: Improves the invoking api method and supports refreshing credential automatically. ([#8449](https://github.com/aliyun/terraform-provider-alicloud/issues/8449))
- resource/alicloud_resource_manager_account: add retry for ConcurrentCallNotSupported when update and delete. ([#8399](https://github.com/aliyun/terraform-provider-alicloud/issues/8399))
- resource/alicloud_click_house_db_cluster: add support to creating cold storage. ([#8407](https://github.com/aliyun/terraform-provider-alicloud/issues/8407))
- resource/alicloud_click_house_db_cluster: add support to open public connection. ([#8413](https://github.com/aliyun/terraform-provider-alicloud/issues/8413))
- resource/alicloud_click_house_db_cluster: add support for resource group. ([#8419](https://github.com/aliyun/terraform-provider-alicloud/issues/8419))
- resource/alicloud_db_instance: insert optimized_writes. ([#8425](https://github.com/aliyun/terraform-provider-alicloud/issues/8425))
- resource/alicloud_instance: mark 'system_disk_kms_key_id' as computed. ([#8431](https://github.com/aliyun/terraform-provider-alicloud/issues/8431))
- resource/alicloud_vpc_gateway_endpoint: Add new attribute route_tables. ([#8444](https://github.com/aliyun/terraform-provider-alicloud/issues/8444))
- resource/alicloud_alb_server_group: Mark connection_drain_config, sticky_session_config as Computed. ([#8446](https://github.com/aliyun/terraform-provider-alicloud/issues/8446))
- resource/alicloud_cloud_sso_scim_server_credential: Added the field credential_secret_file, credential_type, create_time, expire_time. ([#8447](https://github.com/aliyun/terraform-provider-alicloud/issues/8447))
- resource/alicloud_pai_service: Removed labels and support new attribute tags. ([#8452](https://github.com/aliyun/terraform-provider-alicloud/issues/8452))
- resource/alicloud_ecs_launch_template: Added the field network_interfaces.delete_on_release. ([#8454](https://github.com/aliyun/terraform-provider-alicloud/issues/8454))
- resource/alicloud_adb_db_cluster_lake_version: Added the field product_form, product_version, reserved_node_size, reserved_node_count, disk_encryption, kms_id, enable_ssl; Changed the field compute_resource, storage_resource from Required to Optional. ([#8460](https://github.com/aliyun/terraform-provider-alicloud/issues/8460))
- resource/alicloud_ess_scaling_rule: add attributef of hybrid_monitor_namespace, hybrid_metrics and metric_type. ([#8463](https://github.com/aliyun/terraform-provider-alicloud/issues/8463))
- resource/alicloud_oos_execution: Improves the waiting status(Success, Failed, Cancelled, Skipped) after creating the resource. ([#8464](https://github.com/aliyun/terraform-provider-alicloud/issues/8464))
- resource/alicloud_ess_scaling_group: add attributes of compensate_with_on_demand, capacity_options_on_demand_base_capacity, capacity_options_on_demand_percentage_above_base_capacity, capacity_options_compensate_with_on_demand and capacity_options_spot_auto_replace_on_demand. ([#8466](https://github.com/aliyun/terraform-provider-alicloud/issues/8466))
- resource/alicloud_ram_group: Refactored the resource alicloud_ram_group; Added the field group_name, create_time; Deprecated the field name. ([#8467](https://github.com/aliyun/terraform-provider-alicloud/issues/8467))
- resource/alicloud_threat_detection_anti_brute_force_rule: Improves document and remove invalid field anti_brute_force_rule_id. ([#8468](https://github.com/aliyun/terraform-provider-alicloud/issues/8468))
- resource/alicloud_ram_login_profile: Improves the invkoing api method. ([#8469](https://github.com/aliyun/terraform-provider-alicloud/issues/8469))
- resource/alicloud_ims_oidc_provider: Improves the invkoing api method. ([#8470](https://github.com/aliyun/terraform-provider-alicloud/issues/8470))
- resource/alicloud_vpc_ipv6_address: Support new attribute address_type and ipv6_address. ([#8471](https://github.com/aliyun/terraform-provider-alicloud/issues/8471))
- resource/alicloud_route_table: Add new attribute route_propagation_enable. ([#8472](https://github.com/aliyun/terraform-provider-alicloud/issues/8472))
- resource/alicloud_ram_saml_provider: Improves the invkoing api method. ([#8473](https://github.com/aliyun/terraform-provider-alicloud/issues/8473))
- resource/alicloud_ram_role_policy_attachment: Refactored the resource alicloud_ram_role_policy_attachment. ([#8476](https://github.com/aliyun/terraform-provider-alicloud/issues/8476))
- resource/alicloud_ebs_disk_replica_pair: Add new attributes one_shot, reverse_replicate and tags. ([#8478](https://github.com/aliyun/terraform-provider-alicloud/issues/8478))
- resource/alicloud_ebs_disk_replica_group: Add new attributes disk_replica_group_name, one_shot, pair_ids, resource_group_id, tags and reverse_replicate. ([#8479](https://github.com/aliyun/terraform-provider-alicloud/issues/8479))
- resource/alicloud_selectdb_db_instance: Add attributes of admin_pass, support creating 4.0 instance, fix instance status. resource/alicloud_selectdb_db_cluster: fix instance status. ([#8485](https://github.com/aliyun/terraform-provider-alicloud/issues/8485))
- resource/alicloud_adb_db_cluster_lake_version: Added the field period; Supported payment_type set to Subscription. ([#8490](https://github.com/aliyun/terraform-provider-alicloud/issues/8490))
- resource/alicloud_oss_bucket: Create bucket with server side encryption. ([#8494](https://github.com/aliyun/terraform-provider-alicloud/issues/8494))
- resource/alicloud_nlb_load_balancer: Add new attribute cps, zone_mappings.ipv6_local_addresses. ([#8496](https://github.com/aliyun/terraform-provider-alicloud/issues/8496))
- resource/alicloud_rocketmq_instance: Added the field acl_info, ip_whitelists, product_info.storage_secret_key, product_info.storage_encryption, product_info.trace_on, region_id; Deprecated the field network_info.internet_info.ip_whitelist, network_info.vpc_info.vswitch_id. ([#8501](https://github.com/aliyun/terraform-provider-alicloud/issues/8501))
- resource/alicloud_nlb_server_group_server_attachment: change ID fields. ([#8502](https://github.com/aliyun/terraform-provider-alicloud/issues/8502))
- resource/alicloud_cen_transit_route_table_aggregation: Add new attribute transit_route_table_aggregation_scope_list. ([#8503](https://github.com/aliyun/terraform-provider-alicloud/issues/8503))
- data-source/alicloud_cs_managed_kubernetes_clusters: support state and rrsa_config. ([#8477](https://github.com/aliyun/terraform-provider-alicloud/issues/8477))
- docs: Improves link for vpcpeer. ([#8457](https://github.com/aliyun/terraform-provider-alicloud/issues/8457))
- docs: Improves description for ram_saml_provider. ([#8475](https://github.com/aliyun/terraform-provider-alicloud/issues/8475))
- docs: Improves link for vpcipam. ([#8484](https://github.com/aliyun/terraform-provider-alicloud/issues/8484))
- docs: Improves link for cen_transit_route_table_aggregation. ([#8506](https://github.com/aliyun/terraform-provider-alicloud/issues/8506))
- docs: Improves link for esa_record. ([#8508](https://github.com/aliyun/terraform-provider-alicloud/issues/8508))
- docs: Improves link for esa. ([#8509](https://github.com/aliyun/terraform-provider-alicloud/issues/8509))
- testcase: skip resource alicloud_click_house_db_cluster testcase results from an api bug. ([#8488](https://github.com/aliyun/terraform-provider-alicloud/issues/8488))

BUG FIXES:

- resource/alicloud_ess_scheduled_task: fix desired_capacity set zero. ([#8351](https://github.com/aliyun/terraform-provider-alicloud/issues/8351))
- resource/alicloud_fc_layer_version: fix loading the file content instead of base64 encoded payload for uploading the zipfile. ([#8391](https://github.com/aliyun/terraform-provider-alicloud/issues/8391))
- resource/alicloud_kvstore_instance: Fixed the update error caused by engine_version, read_only_count, slave_read_only_count. ([#8450](https://github.com/aliyun/terraform-provider-alicloud/issues/8450))
- resource/alicloud_ros_stack: Fixes the Throttling.User error when refreshing the resource state. ([#8453](https://github.com/aliyun/terraform-provider-alicloud/issues/8453))
- resource/alicloud_kms_instance: Fixed renew_period, renew_status invalid error. ([#8455](https://github.com/aliyun/terraform-provider-alicloud/issues/8455))
- resource/alicloud_cdn_domain_new: Fixes the SSLPri.MissingParameter error when updateing the certificate_config. ([#8459](https://github.com/aliyun/terraform-provider-alicloud/issues/8459))
- resource/alicloud_ecs_disk: Fixed the diff error caused by field kms_key_id. ([#8492](https://github.com/aliyun/terraform-provider-alicloud/issues/8492))
- resource/alicloud_dfs_mount_point: Fixed alias_prefix invalid error. ([#8495](https://github.com/aliyun/terraform-provider-alicloud/issues/8495))
- resource/alicloud_cs_managed_kubernetes: fix cluster_domain on create operation; support update timezone and security_group_id; support zone_ids to set up vpc network automatically. ([#8500](https://github.com/aliyun/terraform-provider-alicloud/issues/8500))
- resource/alicloud_alikafka_sasl_acl: Fixes the resource not error when the user_name is *. ([#8518](https://github.com/aliyun/terraform-provider-alicloud/issues/8518))

## 1.244.0 (February 28, 2025)

- **New Resource:** `alicloud_esa_https_basic_configuration` ([#8386](https://github.com/aliyun/terraform-provider-alicloud/issues/8386))
- **New Resource:** `alicloud_esa_compression_rule` ([#8404](https://github.com/aliyun/terraform-provider-alicloud/issues/8404))
- **New Resource:** `alicloud_esa_https_application_configuration` ([#8408](https://github.com/aliyun/terraform-provider-alicloud/issues/8408))
- **New Resource:** `alicloud_tag_associated_rule` ([#8409](https://github.com/aliyun/terraform-provider-alicloud/issues/8409))
- **New Resource:** `alicloud_esa_network_optimization` ([#8415](https://github.com/aliyun/terraform-provider-alicloud/issues/8415))
- **New Resource:** `alicloud_esa_cache_rule` ([#8417](https://github.com/aliyun/terraform-provider-alicloud/issues/8417))
- **New Resource:** `alicloud_esa_origin_rule` ([#8418](https://github.com/aliyun/terraform-provider-alicloud/issues/8418))
- **New Resource:** `alicloud_esa_image_transform` ([#8420](https://github.com/aliyun/terraform-provider-alicloud/issues/8420))
- **New Resource:** `alicloud_esa_waiting_room` ([#8421](https://github.com/aliyun/terraform-provider-alicloud/issues/8421))
- **New Resource:** `alicloud_esa_origin_pool` ([#8422](https://github.com/aliyun/terraform-provider-alicloud/issues/8422))
- **New Resource:** `alicloud_esa_waiting_room_event` ([#8423](https://github.com/aliyun/terraform-provider-alicloud/issues/8423))
- **New Resource:** `alicloud_esa_waiting_room_rule` ([#8424](https://github.com/aliyun/terraform-provider-alicloud/issues/8424))
- **New Resource:** `alicloud_esa_certificate` ([#8428](https://github.com/aliyun/terraform-provider-alicloud/issues/8428))
- **New Resource:** `alicloud_esa_client_certificate` ([#8432](https://github.com/aliyun/terraform-provider-alicloud/issues/8432))
- **New Resource:** `alicloud_esa_client_ca_certificate` ([#8433](https://github.com/aliyun/terraform-provider-alicloud/issues/8433))
- **New Resource:** `alicloud_esa_kv_namespace` ([#8438](https://github.com/aliyun/terraform-provider-alicloud/issues/8438))
- **New Data Source:** `alicloud_esa_sites` ([#8405](https://github.com/aliyun/terraform-provider-alicloud/issues/8405))

ENHANCEMENTS:

- provider: improves the argument oidc_token setting. ([#8445](https://github.com/aliyun/terraform-provider-alicloud/issues/8445))
- client: Fixes the getting fc endpoint failed error. ([#8395](https://github.com/aliyun/terraform-provider-alicloud/issues/8395))
- BPStudio: Improves the invoking api method and supports refreshing credential automatically. ([#8299](https://github.com/aliyun/terraform-provider-alicloud/issues/8299))
- CloudControl: Improves the invoking api method and supports refreshing credential automatically. ([#8357](https://github.com/aliyun/terraform-provider-alicloud/issues/8357))
- resource/alicloud_message_service_queue: Added the field dlq_policy. ([#8397](https://github.com/aliyun/terraform-provider-alicloud/issues/8397))
- resource/alicloud_message_service_subscription: Refactored the resource alicloud_message_service_subscription; Added the field create_time, dlq_policy. ([#8400](https://github.com/aliyun/terraform-provider-alicloud/issues/8400))
- resource/alicloud_esa_site: Supports attribute add_client_geolocation_header, add_real_client_ip_header, etc. ([#8402](https://github.com/aliyun/terraform-provider-alicloud/issues/8402))
- resource/alicloud_alb_listener_acl_attachment: Fixed bug while read acl_id. ([#8411](https://github.com/aliyun/terraform-provider-alicloud/issues/8411))
- resource/alicloud_api_gateway_instance: Mark attribute instance_spec modifiable. ([#8414](https://github.com/aliyun/terraform-provider-alicloud/issues/8414))
- resource/alicloud_ens_vswitch: Refactored the resource alicloud_ens_vswitch; Updated action DescribeVSwitches to DescribeVSwitchAttributes to improve the read; Improved alicloud_ens_vswitch testcase. ([#8426](https://github.com/aliyun/terraform-provider-alicloud/issues/8426))
- resource/alicloud_cloud_phone_instance_group: Supports new attribute vswitch_id. ([#8427](https://github.com/aliyun/terraform-provider-alicloud/issues/8427))
- resource/alicloud_express_connect_router_vbr_child_instance: Added retry strategy for error code OperationDenied.VbrHasRouteEntryInMiddleStatus; Improved alicloud_express_connect_router_vbr_child_instance testcase. ([#8429](https://github.com/aliyun/terraform-provider-alicloud/issues/8429))
- data-source/alicloud_esa_sites: Supports filter by access_type, coverage, etc. ([#8406](https://github.com/aliyun/terraform-provider-alicloud/issues/8406))
- docs: Improves system_disk_size description of ess_scaling_configuration. ([#8389](https://github.com/aliyun/terraform-provider-alicloud/issues/8389))
- docs: Adds more valid values description for the field_type. ([#8392](https://github.com/aliyun/terraform-provider-alicloud/issues/8392))
- docs: corrects the resource alicloud_nlb_server_group argument preserve_client_ip_enabled default, and add a note. ([#8393](https://github.com/aliyun/terraform-provider-alicloud/issues/8393))
- docs: Fixed invalid link for alicloud_express_connect_router_interface. ([#8401](https://github.com/aliyun/terraform-provider-alicloud/issues/8401))
- docs: Improves description for cbwp. ([#8430](https://github.com/aliyun/terraform-provider-alicloud/issues/8430))
- docs: Improves description for esa. ([#8436](https://github.com/aliyun/terraform-provider-alicloud/issues/8436))
- docs: Improves description for esa_https_application_configuration. ([#8437](https://github.com/aliyun/terraform-provider-alicloud/issues/8437))
- docs: Improves description for esa_certificate. ([#8439](https://github.com/aliyun/terraform-provider-alicloud/issues/8439))
- docs: Improves link for esa. ([#8440](https://github.com/aliyun/terraform-provider-alicloud/issues/8440))
- docs: Fix invalid link of esa. ([#8441](https://github.com/aliyun/terraform-provider-alicloud/issues/8441))
- testcase: Improves test case for gwlb. ([#8434](https://github.com/aliyun/terraform-provider-alicloud/issues/8434))

BUG FIXES:

- resource/alicloud_message_service_endpoint: Fixed the create error caused by field endpoint_enabled. ([#8394](https://github.com/aliyun/terraform-provider-alicloud/issues/8394))

## 1.243.0 (February 20, 2025)

- **New Resource:** `alicloud_ack_one_membership_attachment` ([#8276](https://github.com/aliyun/terraform-provider-alicloud/issues/8276))
- **New Resource:** `alicloud_esa_rewrite_url_rule` ([#8277](https://github.com/aliyun/terraform-provider-alicloud/issues/8277))
- **New Resource:** `alicloud_esa_redirect_rule` ([#8277](https://github.com/aliyun/terraform-provider-alicloud/issues/8277))
- **New Resource:** `alicloud_esa_http_response_header_modification_rule` ([#8277](https://github.com/aliyun/terraform-provider-alicloud/issues/8277))
- **New Resource:** `alicloud_message_service_endpoint` ([#8310](https://github.com/aliyun/terraform-provider-alicloud/issues/8310))
- **New Resource:** `alicloud_message_service_endpoint_acl` ([#8314](https://github.com/aliyun/terraform-provider-alicloud/issues/8314))
- **New Resource:** `alicloud_cloud_phone_policy` ([#8328](https://github.com/aliyun/terraform-provider-alicloud/issues/8328))
- **New Resource:** `alicloud_cloud_phone_key_pair` ([#8361](https://github.com/aliyun/terraform-provider-alicloud/issues/8361))
- **New Resource:** `alicloud_cloud_phone_image` ([#8362](https://github.com/aliyun/terraform-provider-alicloud/issues/8362))
- **New Resource:** `alicloud_vpc_ipam_ipam_resource_discovery` ([#8367](https://github.com/aliyun/terraform-provider-alicloud/issues/8367))
- **New Data Source:** `alicloud_emrv2_cluster_instances` ([#8283](https://github.com/aliyun/terraform-provider-alicloud/issues/8283))
- **New Data Source:** `alicloud_cloud_firewall_vpc_cen_tr_firewalls` ([#8327](https://github.com/aliyun/terraform-provider-alicloud/issues/8327))
- **New Data Source:** `alicloud_cloud_firewall_nat_firewalls` ([#8330](https://github.com/aliyun/terraform-provider-alicloud/issues/8330))

ENHANCEMENTS:

- client: Improved cloudphone client. ([#8316](https://github.com/aliyun/terraform-provider-alicloud/issues/8316))
- client: changes WithCenClient to WithCbnClient. ([#8336](https://github.com/aliyun/terraform-provider-alicloud/issues/8336))
- client: more product client supports refresh credentials automatically and improves the getting endpoint method. ([#8338](https://github.com/aliyun/terraform-provider-alicloud/issues/8338))
- client: Improves the init client method by avoiding concurrent map writes when appending useragent; data-source/alicloud_instances: Removes the useless code; data-source/alicloud_security_group_rules: removes the useless codes. ([#8346](https://github.com/aliyun/terraform-provider-alicloud/issues/8346))
- client: Improves the fetching endpoints rules. ([#8348](https://github.com/aliyun/terraform-provider-alicloud/issues/8348))
- client: Supports more api method when request invoking needs api name. ([#8354](https://github.com/aliyun/terraform-provider-alicloud/issues/8354))
- Aligreen: Improves the invoking api method and supports refreshing credential automatically. ([#8186](https://github.com/aliyun/terraform-provider-alicloud/issues/8186))
- ExpressConnectRouter: Improves the invoking api method and supports refreshing credential automatically. ([#8187](https://github.com/aliyun/terraform-provider-alicloud/issues/8187))
- Cen: Improves the invoking api method and supports refreshing credential automatically. ([#8188](https://github.com/aliyun/terraform-provider-alicloud/issues/8188))
- DFS: Improves the invoking api method and supports refreshing credential automatically. ([#8189](https://github.com/aliyun/terraform-provider-alicloud/issues/8189))
- Cms: Improves the invoking api method and supports refreshing credential automatically. ([#8191](https://github.com/aliyun/terraform-provider-alicloud/issues/8191))
- ExpressConnect: Improves the invoking api method and supports refreshing credential automatically. ([#8192](https://github.com/aliyun/terraform-provider-alicloud/issues/8192))
- VpnGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8193](https://github.com/aliyun/terraform-provider-alicloud/issues/8193))
- CBWP: Improves the invoking api method and supports refreshing credential automatically. ([#8194](https://github.com/aliyun/terraform-provider-alicloud/issues/8194))
- EIP: Improves the invoking api method and supports refreshing credential automatically. ([#8195](https://github.com/aliyun/terraform-provider-alicloud/issues/8195))
- NatGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8196](https://github.com/aliyun/terraform-provider-alicloud/issues/8196))
- VpnGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8197](https://github.com/aliyun/terraform-provider-alicloud/issues/8197))
- HaVip: Improves the invoking api method and supports refreshing credential automatically. ([#8198](https://github.com/aliyun/terraform-provider-alicloud/issues/8198))
- VpcIpv4&Ipv6Resources: Improves the invoking api method and supports refreshing credential automatically. ([#8199](https://github.com/aliyun/terraform-provider-alicloud/issues/8199))
- RDS: Improves the invoking api method and supports refreshing credential automatically. ([#8200](https://github.com/aliyun/terraform-provider-alicloud/issues/8200))
- Vpc: Improves the invoking api method and supports refreshing credential automatically. ([#8201](https://github.com/aliyun/terraform-provider-alicloud/issues/8201))
- PolarDB: Improves the invoking api method and supports refreshing credential automatically. ([#8202](https://github.com/aliyun/terraform-provider-alicloud/issues/8202))
- DRDS: Improves the invoking api method and supports refreshing credential automatically. ([#8203](https://github.com/aliyun/terraform-provider-alicloud/issues/8203))
- BastionHost: Improves the invoking api method and supports refreshing credential automatically. ([#8204](https://github.com/aliyun/terraform-provider-alicloud/issues/8204))
- Lindorm: Improves the invoking api method and supports refreshing credential automatically. ([#8205](https://github.com/aliyun/terraform-provider-alicloud/issues/8205))
- OceanBase: Improves the invoking api method and supports refreshing credential automatically. ([#8206](https://github.com/aliyun/terraform-provider-alicloud/issues/8206))
- ClickHouse: Improves the invoking api method and supports refreshing credential automatically. ([#8207](https://github.com/aliyun/terraform-provider-alicloud/issues/8207))
- SelectDB: Improves the invoking api method and supports refreshing credential automatically. ([#8208](https://github.com/aliyun/terraform-provider-alicloud/issues/8208))
- Dts: Improves the invoking api method and supports refreshing credential automatically. ([#8209](https://github.com/aliyun/terraform-provider-alicloud/issues/8209))
- DAS: Improves the invoking api method and supports refreshing credential automatically. ([#8210](https://github.com/aliyun/terraform-provider-alicloud/issues/8210))
- DBFS: Improves the invoking api method and supports refreshing credential automatically. ([#8211](https://github.com/aliyun/terraform-provider-alicloud/issues/8211))
- Eais: Improves the invoking api method and supports refreshing credential automatically. ([#8212](https://github.com/aliyun/terraform-provider-alicloud/issues/8212))
- DatabaseGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8213](https://github.com/aliyun/terraform-provider-alicloud/issues/8213))
- Cloudauth: Improves the invoking api method and supports refreshing credential automatically. ([#8214](https://github.com/aliyun/terraform-provider-alicloud/issues/8214))
- IMP: Improves the invoking api method and supports refreshing credential automatically. ([#8215](https://github.com/aliyun/terraform-provider-alicloud/issues/8215))
- Mhub: Improves the invoking api method and supports refreshing credential automatically. ([#8216](https://github.com/aliyun/terraform-provider-alicloud/issues/8216))
- Ons: Improves the invoking api method and supports refreshing credential automatically. ([#8217](https://github.com/aliyun/terraform-provider-alicloud/issues/8217))
- Fnf: Improves the invoking api method and supports refreshing credential automatically. ([#8218](https://github.com/aliyun/terraform-provider-alicloud/issues/8218))
- Ros: Improves the invoking api method and supports refreshing credential automatically. ([#8219](https://github.com/aliyun/terraform-provider-alicloud/issues/8219))
- PVTZ: Improves the invoking api method and supports refreshing credential automatically. ([#8220](https://github.com/aliyun/terraform-provider-alicloud/issues/8220))
- MaxCompute: Improves the invoking api method and supports refreshing credential automatically. ([#8221](https://github.com/aliyun/terraform-provider-alicloud/issues/8221))
- ResourceSharing: Improves the invoking api method and supports refreshing credential automatically. ([#8222](https://github.com/aliyun/terraform-provider-alicloud/issues/8222))
- ECI: Improves the invoking api method and supports refreshing credential automatically. ([#8223](https://github.com/aliyun/terraform-provider-alicloud/issues/8223))
- Actiontrail: Improves the invoking api method and supports refreshing credential automatically. ([#8224](https://github.com/aliyun/terraform-provider-alicloud/issues/8224))
- Mse: Improves the invoking api method and supports refreshing credential automatically. ([#8225](https://github.com/aliyun/terraform-provider-alicloud/issues/8225))
- BrainIndustrial: Improves the invoking api method and supports refreshing credential automatically. ([#8226](https://github.com/aliyun/terraform-provider-alicloud/issues/8226))
- Eipanycast: Improves the invoking api method and supports refreshing credential automatically. ([#8227](https://github.com/aliyun/terraform-provider-alicloud/issues/8227))
- OOS: Improves the invoking api method and supports refreshing credential automatically. ([#8228](https://github.com/aliyun/terraform-provider-alicloud/issues/8228))
- IMS: Improves the invoking api method and supports refreshing credential automatically. ([#8229](https://github.com/aliyun/terraform-provider-alicloud/issues/8229))
- ResourceManager: Improves the invoking api method and supports refreshing credential automatically. ([#8230](https://github.com/aliyun/terraform-provider-alicloud/issues/8230))
- Nas: Improves the invoking api method and supports refreshing credential automatically. ([#8232](https://github.com/aliyun/terraform-provider-alicloud/issues/8232))
- DmsEnterprise: Improves the invoking api method and supports refreshing credential automatically. ([#8233](https://github.com/aliyun/terraform-provider-alicloud/issues/8233))
- CloudStorageGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8234](https://github.com/aliyun/terraform-provider-alicloud/issues/8234))
- Slb: Improves the invoking api method and supports refreshing credential automatically. ([#8236](https://github.com/aliyun/terraform-provider-alicloud/issues/8236))
- Kms: Improves the invoking api method and supports refreshing credential automatically. ([#8237](https://github.com/aliyun/terraform-provider-alicloud/issues/8237))
- Alidns: Improves the invoking api method and supports refreshing credential automatically. ([#8238](https://github.com/aliyun/terraform-provider-alicloud/issues/8238))
- Directmail: Improves the invoking api method and supports refreshing credential automatically. ([#8239](https://github.com/aliyun/terraform-provider-alicloud/issues/8239))
- EventBridge: Improves the invoking api method and supports refreshing credential automatically. ([#8240](https://github.com/aliyun/terraform-provider-alicloud/issues/8240))
- Amqp: Improves the invoking api method and supports refreshing credential automatically. ([#8241](https://github.com/aliyun/terraform-provider-alicloud/issues/8241))
- Cassandra: Improves the invoking api method and supports refreshing credential automatically. ([#8242](https://github.com/aliyun/terraform-provider-alicloud/issues/8242))
- Hbr: Improves the invoking api method and supports refreshing credential automatically. ([#8243](https://github.com/aliyun/terraform-provider-alicloud/issues/8243))
- Arms: Improves the invoking api method and supports refreshing credential automatically. ([#8244](https://github.com/aliyun/terraform-provider-alicloud/issues/8244))
- SAE: Improves the invoking api method and supports refreshing credential automatically. ([#8245](https://github.com/aliyun/terraform-provider-alicloud/issues/8245))
- Alb: Improves the invoking api method and supports refreshing credential automatically. ([#8247](https://github.com/aliyun/terraform-provider-alicloud/issues/8247))
- Ecd: Improves the invoking api method and supports refreshing credential automatically. ([#8249](https://github.com/aliyun/terraform-provider-alicloud/issues/8249))
- Ecp: Improves the invoking api method and supports refreshing credential automatically. ([#8250](https://github.com/aliyun/terraform-provider-alicloud/issues/8250))
- Scdn: Improves the invoking api method and supports refreshing credential automatically. ([#8251](https://github.com/aliyun/terraform-provider-alicloud/issues/8251))
- Dataworks: Improves the invoking api method and supports refreshing credential automatically. ([#8252](https://github.com/aliyun/terraform-provider-alicloud/issues/8252))
- Cdn: Improves the invoking api method and supports refreshing credential automatically. ([#8253](https://github.com/aliyun/terraform-provider-alicloud/issues/8253))
- Cddc: Improves the invoking api method and supports refreshing credential automatically. ([#8254](https://github.com/aliyun/terraform-provider-alicloud/issues/8254))
- ThreatDetection: Improves the invoking api method and supports refreshing credential automatically. ([#8255](https://github.com/aliyun/terraform-provider-alicloud/issues/8255))
- DFS: Improves the invoking api method and supports refreshing credential automatically. ([#8256](https://github.com/aliyun/terraform-provider-alicloud/issues/8256))
- EHPC: Improves the invoking api method and supports refreshing credential automatically. ([#8257](https://github.com/aliyun/terraform-provider-alicloud/issues/8257))
- ENS: Improves the invoking api method and supports refreshing credential automatically. ([#8258](https://github.com/aliyun/terraform-provider-alicloud/issues/8258))
- iot: Improves the invoking api method and supports refreshing credential automatically. ([#8259](https://github.com/aliyun/terraform-provider-alicloud/issues/8259))
- imm: Improves the invoking api method and supports refreshing credential automatically. ([#8261](https://github.com/aliyun/terraform-provider-alicloud/issues/8261))
- cloudsso: Improves the invoking api method and supports refreshing credential automatically. ([#8262](https://github.com/aliyun/terraform-provider-alicloud/issues/8262))
- SimpleApplicationServer: Improves the invoking api method and supports refreshing credential automatically. ([#8263](https://github.com/aliyun/terraform-provider-alicloud/issues/8263))
- vs: Improves the invoking api method and supports refreshing credential automatically. ([#8265](https://github.com/aliyun/terraform-provider-alicloud/issues/8265))
- quickbi: Improves the invoking api method and supports refreshing credential automatically. ([#8266](https://github.com/aliyun/terraform-provider-alicloud/issues/8266))
- DevopsRdc: Improves the invoking api method and supports refreshing credential automatically. ([#8267](https://github.com/aliyun/terraform-provider-alicloud/issues/8267))
- VOD: Improves the invoking api method and supports refreshing credential automatically. ([#8268](https://github.com/aliyun/terraform-provider-alicloud/issues/8268))
- OpenSearch: Improves the invoking api method and supports refreshing credential automatically. ([#8269](https://github.com/aliyun/terraform-provider-alicloud/issues/8269))
- GraphDatabase: Improves the invoking api method and supports refreshing credential automatically. ([#8270](https://github.com/aliyun/terraform-provider-alicloud/issues/8270))
- ServiceMesh: Improves the invoking api method and supports refreshing credential automatically. ([#8271](https://github.com/aliyun/terraform-provider-alicloud/issues/8271))
- CR: Improves the invoking api method and supports refreshing credential automatically. ([#8272](https://github.com/aliyun/terraform-provider-alicloud/issues/8272))
- Alikafka: Improves the invoking api method and supports refreshing credential automatically. ([#8273](https://github.com/aliyun/terraform-provider-alicloud/issues/8273))
- ESS: Improves the invoking api method and supports refreshing credential automatically. ([#8279](https://github.com/aliyun/terraform-provider-alicloud/issues/8279))
- DdosBasic: Improves the invoking api method and supports refreshing credential automatically. ([#8281](https://github.com/aliyun/terraform-provider-alicloud/issues/8281))
- Smartag: Improves the invoking api method and supports refreshing credential automatically. ([#8282](https://github.com/aliyun/terraform-provider-alicloud/issues/8282))
- Tag: Improves the invoking api method and supports refreshing credential automatically. ([#8285](https://github.com/aliyun/terraform-provider-alicloud/issues/8285))
- Edas: Improves the invoking api method and supports refreshing credential automatically. ([#8286](https://github.com/aliyun/terraform-provider-alicloud/issues/8286))
- Schedulerx: Improves the invoking api method and supports refreshing credential automatically. ([#8287](https://github.com/aliyun/terraform-provider-alicloud/issues/8287))
- FC: Improves the invoking api method and supports refreshing credential automatically. ([#8288](https://github.com/aliyun/terraform-provider-alicloud/issues/8288))
- DdosBgp: Improves the invoking api method and supports refreshing credential automatically. ([#8291](https://github.com/aliyun/terraform-provider-alicloud/issues/8291))
- ApiGateway: Improves the invoking api method and supports refreshing credential automatically. ([#8292](https://github.com/aliyun/terraform-provider-alicloud/issues/8292))
- DBS: Improves the invoking api method and supports refreshing credential automatically. ([#8294](https://github.com/aliyun/terraform-provider-alicloud/issues/8294))
- Nlb: Improves the invoking api method and supports refreshing credential automatically. ([#8295](https://github.com/aliyun/terraform-provider-alicloud/issues/8295))
- Ebs: Improves the invoking api method and supports refreshing credential automatically. ([#8296](https://github.com/aliyun/terraform-provider-alicloud/issues/8296))
- MNS: Improves the invoking api method and supports refreshing credential automatically. ([#8297](https://github.com/aliyun/terraform-provider-alicloud/issues/8297))
- MongoDB: Improves the invoking api method and supports refreshing credential automatically. ([#8298](https://github.com/aliyun/terraform-provider-alicloud/issues/8298))
- ServiceCatalog: Improves the invoking api method and supports refreshing credential automatically. ([#8300](https://github.com/aliyun/terraform-provider-alicloud/issues/8300))
- eflo: Improves the invoking api method and supports refreshing credential automatically. ([#8301](https://github.com/aliyun/terraform-provider-alicloud/issues/8301))
- ApiG: Improves the invoking api method and supports refreshing credential automatically. ([#8302](https://github.com/aliyun/terraform-provider-alicloud/issues/8302))
- VpcIpam: Improves the invoking api method and supports refreshing credential automatically. ([#8304](https://github.com/aliyun/terraform-provider-alicloud/issues/8304))
- Gwlb: Improves the invoking api method and supports refreshing credential automatically. ([#8305](https://github.com/aliyun/terraform-provider-alicloud/issues/8305))
- ESA: Improves the invoking api method and supports refreshing credential automatically. ([#8306](https://github.com/aliyun/terraform-provider-alicloud/issues/8306))
- Pai: Improves the invoking api method and supports refreshing credential automatically. ([#8307](https://github.com/aliyun/terraform-provider-alicloud/issues/8307))
- Cbn: Improves the invoking api method and supports refreshing credential automatically. ([#8311](https://github.com/aliyun/terraform-provider-alicloud/issues/8311))
- Chatbot: Improves the invoking api method and supports refreshing credential automatically. ([#8322](https://github.com/aliyun/terraform-provider-alicloud/issues/8322))
- ComputeNest: Improves the invoking api method and supports refreshing credential automatically. ([#8323](https://github.com/aliyun/terraform-provider-alicloud/issues/8323))
- RocketMQ: Improves the invoking api method and supports refreshing credential automatically. ([#8325](https://github.com/aliyun/terraform-provider-alicloud/issues/8325))
- BrainIndustrial: Removes the useless response checking. ([#8326](https://github.com/aliyun/terraform-provider-alicloud/issues/8326))
- msc: Removes the useless response checking. ([#8329](https://github.com/aliyun/terraform-provider-alicloud/issues/8329))
- AckOne: Improves the invoking api method and supports refreshing credential automatically. ([#8339](https://github.com/aliyun/terraform-provider-alicloud/issues/8339))
- Hologram: Improves the invoking api method and supports refreshing credential automatically. ([#8341](https://github.com/aliyun/terraform-provider-alicloud/issues/8341))
- Ecs: Improves the invoking api method and supports refreshing credential automatically. ([#8344](https://github.com/aliyun/terraform-provider-alicloud/issues/8344))
- Emr: Improves the invoking api method and supports refreshing credential automatically. ([#8352](https://github.com/aliyun/terraform-provider-alicloud/issues/8352))
- ACK: Improves the invoking api method and supports refreshing credential automatically. ([#8353](https://github.com/aliyun/terraform-provider-alicloud/issues/8353))
- ElasticSearch: Improves the invoking api method and supports refreshing credential automatically. ([#8355](https://github.com/aliyun/terraform-provider-alicloud/issues/8355))
- GPDB: Improves the invoking api method and supports refreshing credential automatically. ([#8356](https://github.com/aliyun/terraform-provider-alicloud/issues/8356))
- resource/alicloud_threat_detection_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8126](https://github.com/aliyun/terraform-provider-alicloud/issues/8126))
- resource/alicloud_maxcompute_project: Support modify default_quota; data-source/alicloud_maxcompute_projects: Optimize code implementation. ([#8162](https://github.com/aliyun/terraform-provider-alicloud/issues/8162))
- resource/alicloud_cs_kubernetes: remove default value of load_balancer_spec. ([#8164](https://github.com/aliyun/terraform-provider-alicloud/issues/8164))
- resource/alicloud_cs_kubernetes_node_pool: support param ram_role_name; support kubelet_configuration params. ([#8165](https://github.com/aliyun/terraform-provider-alicloud/issues/8165))
- resource/alicloud_esa_rate_plan_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8174](https://github.com/aliyun/terraform-provider-alicloud/issues/8174))
- resource/alicloud_rocketmq_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8175](https://github.com/aliyun/terraform-provider-alicloud/issues/8175))
- resource/alicloud_ddoscoo_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8176](https://github.com/aliyun/terraform-provider-alicloud/issues/8176))
- resource/alicloud_cloud_monitor_service_basic_public: Improves the invoking api method and supports refreshing credential automatically. ([#8177](https://github.com/aliyun/terraform-provider-alicloud/issues/8177))
- resource/alicloud_ddosbgp_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8179](https://github.com/aliyun/terraform-provider-alicloud/issues/8179))
- resource/alicloud_cloud_monitor_service_enterprise_public: Improves the invoking api method and supports refreshing credential automatically; data-source/alicloud_cms_site_monitors: Improves the invoking api method and supports refreshing credential automatically. ([#8190](https://github.com/aliyun/terraform-provider-alicloud/issues/8190))
- resource/alicloud_quotas_template_service: Improves the invoking api method and supports refreshing credential automatically. ([#8231](https://github.com/aliyun/terraform-provider-alicloud/issues/8231))
- resource/alicloud_emrv2_cluster: add node attributes:system_disk_encrypted and system_disk_kms_key_id. ([#8246](https://github.com/aliyun/terraform-provider-alicloud/issues/8246))
- resource/alicloud_ecs_deployment_set: Deprecated the field domain, granularity; Fixed the diff error caused by field strategy, domain, granularity. ([#8248](https://github.com/aliyun/terraform-provider-alicloud/issues/8248))
- resource/alicloud_ack_one_cluster: support update argocd_enabled feature. ([#8260](https://github.com/aliyun/terraform-provider-alicloud/issues/8260))
- resource/alicloud_dfs_vsc_mount_point: Supported for new action BindVscMountPointAlias. ([#8264](https://github.com/aliyun/terraform-provider-alicloud/issues/8264))
- resource/alicloud_nlb_listener: Add new attributes proxy_protocol_config. ([#8280](https://github.com/aliyun/terraform-provider-alicloud/issues/8280))
- resource/alicloud_eip_address: Mark description as Computed. ([#8308](https://github.com/aliyun/terraform-provider-alicloud/issues/8308))
- resource/alicloud_alb_load_balancer: add new attribute zone_mappings.intranet_address, zone_mappings.allocation_id and etc. ([#8309](https://github.com/aliyun/terraform-provider-alicloud/issues/8309))
- resource/alicloud_cs_managed_kubernetes: support param ip_stack. ([#8312](https://github.com/aliyun/terraform-provider-alicloud/issues/8312))
- resource/alicloud_instance: remove the default value for attribute internet_max_bandwidth_out,system_disk_size,internet_charge_type and instance_charge_type. ([#8315](https://github.com/aliyun/terraform-provider-alicloud/issues/8315))
- resource/alicloud_db_instance: sql_collector_config_value insert diffSuppressFunc. ([#8318](https://github.com/aliyun/terraform-provider-alicloud/issues/8318))
- resource/alicloud_db_instance: Optimize execution order. ([#8319](https://github.com/aliyun/terraform-provider-alicloud/issues/8319))
- resource/alicloud_vpc_flow_log: Added the field ip_version, region_id; Improved alicloud_vpc_flow_log testcase. ([#8321](https://github.com/aliyun/terraform-provider-alicloud/issues/8321))
- resource/alicloud_arms_integration_exporter: Removes the useless error checking; resource/alicloud_arms_prometheus: Removes the useless error checking; resource/alicloud_bastionhost_instance: Removes the useless error checking; data-source/alicloud_vpcs: Improves the setting tags. ([#8324](https://github.com/aliyun/terraform-provider-alicloud/issues/8324))
- resource/alicloud_ram_account_alias: using the common request invoking its apis; resource/alicloud_ram_group: using the common request invoking its apis; data-source/alicloud_ram_account_alias: using the commong request invoking its api; client: improves the RAM client by adding read timeout. ([#8332](https://github.com/aliyun/terraform-provider-alicloud/issues/8332))
- resource/alicloud_yundun_dbaudit_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8334](https://github.com/aliyun/terraform-provider-alicloud/issues/8334))
- resource/alicloud_hbr_vault: Refactored the resource alicloud_hbr_vault; Added the field worm_enabled, resource_group_id, tags, region_id, create_time. ([#8337](https://github.com/aliyun/terraform-provider-alicloud/issues/8337))
- resource/alicloud_alb_load_balancer_security_group_attachment: Add new attribute dry_run. ([#8340](https://github.com/aliyun/terraform-provider-alicloud/issues/8340))
- resource/alicloud_realtime_compute_vvp_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8343](https://github.com/aliyun/terraform-provider-alicloud/issues/8343))
- resource/alicloud_hbr_policy: Added the field policy_type; Improved alicloud_hbr_policy testcase. ([#8345](https://github.com/aliyun/terraform-provider-alicloud/issues/8345))
- resource/alicloud_alb_server_group: Add new attribute ipv6_enabled, service_name and dry_run. ([#8347](https://github.com/aliyun/terraform-provider-alicloud/issues/8347))
- resource/alicloud_cloud_phone_policy: Mark camera_redirect, clipboard as Computed. ([#8349](https://github.com/aliyun/terraform-provider-alicloud/issues/8349))
- resource/alicloud_cloud_phone_instance_group: Remove biz_region. ([#8359](https://github.com/aliyun/terraform-provider-alicloud/issues/8359))
- resource/alicloud_cloud_phone_instance: Improves testcase and doc. ([#8360](https://github.com/aliyun/terraform-provider-alicloud/issues/8360))
- resource/alicloud_mse_nacos_config: Support import nacos config when dataId contains colons; data-source/alicloud_mse_nacos_configs: Escape dataId, group, namespace when build Id. ([#8366](https://github.com/aliyun/terraform-provider-alicloud/issues/8366))
- resource/alicloud_tag_policy: Refactored the resource alicloud_tag_policy; Improved alicloud_tag_policy testcase. ([#8369](https://github.com/aliyun/terraform-provider-alicloud/issues/8369))
- resource/alicloud_nlb_server_group: Add new attribute health_check_req and health_check_exp. ([#8370](https://github.com/aliyun/terraform-provider-alicloud/issues/8370))
- resource/alicloud_cs_kubernetes_node_pool: update description of system_disk_size, file_system and mount_target; support more categories for system_disk and data_disks. ([#8377](https://github.com/aliyun/terraform-provider-alicloud/issues/8377))
- resource/alicloud_privatelink_vpc_endpoint: Mark service_id as Computed. ([#8383](https://github.com/aliyun/terraform-provider-alicloud/issues/8383))
- data-source/alicloud_bss_open_api_products: Improves the invkoing api method; data-source/alicloud_bss_open_api_pricing_modules: Improves the invkoing api method. ([#8178](https://github.com/aliyun/terraform-provider-alicloud/issues/8178))
- data-source/alicloud_ga_basic_accelerators: Added the field bandwidth_billing_type. ([#8184](https://github.com/aliyun/terraform-provider-alicloud/issues/8184))
- data-source/alicloud_instance_types: Improves the invoking api method and supports refreshing credential automatically; data-source/alicloud_kvstore_instance_classes: Improves the invoking api method and supports refreshing credential automatically. ([#8185](https://github.com/aliyun/terraform-provider-alicloud/issues/8185))
- data-source/alicloud_cs_managed_kubernetes_clusters: deprecated kubeconfig attribute; data-source/alicloud_cs_kubernetes_clusters: deprecated kubeconfig attribute; data-source/alicloud_cs_serverless_kubernetes_clusters: deprecated kubeconfig attribute; docs: deprecated kubeconfig attribute. ([#8350](https://github.com/aliyun/terraform-provider-alicloud/issues/8350))
- data-source/alicloud_privatelink_vpc_endpoints: Support filter by tags. ([#8379](https://github.com/aliyun/terraform-provider-alicloud/issues/8379))
- docs: Removes the useless note of data-source/alicloud_event_bridge_service. ([#8119](https://github.com/aliyun/terraform-provider-alicloud/issues/8119))
- docs: fix url for resource/alicloud_cs_managed_kubernetes and resource/alicloud_cs_serverless_kubernetes. ([#8173](https://github.com/aliyun/terraform-provider-alicloud/issues/8173))
- docs: Fixed invalid link. ([#8183](https://github.com/aliyun/terraform-provider-alicloud/issues/8183))
- docs: add available note for argocd_enabled parameter. ([#8274](https://github.com/aliyun/terraform-provider-alicloud/issues/8274))
- docs: modify available version info of membership attachment. ([#8284](https://github.com/aliyun/terraform-provider-alicloud/issues/8284))
- docs: Improves link. ([#8289](https://github.com/aliyun/terraform-provider-alicloud/issues/8289))
- docs: Updates the resource alicloud_nlb_server_group attribute preserve_client_ip_enabled default to true in docs. ([#8335](https://github.com/aliyun/terraform-provider-alicloud/issues/8335))
- docs: improve examples for config. ([#8372](https://github.com/aliyun/terraform-provider-alicloud/issues/8372))
- docs: improve examples for esa. ([#8374](https://github.com/aliyun/terraform-provider-alicloud/issues/8374))
- docs: improve examples for express_connect. ([#8376](https://github.com/aliyun/terraform-provider-alicloud/issues/8376))
- docs: improve examples for ram. ([#8378](https://github.com/aliyun/terraform-provider-alicloud/issues/8378))
- docs: improve examples for ecd. ([#8380](https://github.com/aliyun/terraform-provider-alicloud/issues/8380))
- docs: Improves description of nat_gateway. ([#8381](https://github.com/aliyun/terraform-provider-alicloud/issues/8381))
- docs: Fix invalid link of esa. ([#8385](https://github.com/aliyun/terraform-provider-alicloud/issues/8385))
- testcase: Fixed alicloud_ga_bandwidth_package_attachment testcase. ([#8331](https://github.com/aliyun/terraform-provider-alicloud/issues/8331))
- testcase: Fixed alicloud_image_copy testcase. ([#8384](https://github.com/aliyun/terraform-provider-alicloud/issues/8384))
- testcase: Fixed alicloud_havip_attachment testcase. ([#8387](https://github.com/aliyun/terraform-provider-alicloud/issues/8387))

BUG FIXES:

- resource/alicloud_alb_server_group: Fix bug while modify servers.description. ([#8167](https://github.com/aliyun/terraform-provider-alicloud/issues/8167))
- resource/alicloud_cs_managed_kubernetes: fix state typo; resource/alicloud_cs_kubernetes: fix state typo; resource/alicloud_cs_serverless_kubernetes: fix state typo. ([#8342](https://github.com/aliyun/terraform-provider-alicloud/issues/8342))
- resource/alicloud_dts_subscription_job: Fixed the update error caused by tags. ([#8363](https://github.com/aliyun/terraform-provider-alicloud/issues/8363))

## 1.242.0 (January 24, 2025)

- **New Resource:** `alicloud_alb_load_balancer_zone_shifted_attachment` ([#8134](https://github.com/aliyun/terraform-provider-alicloud/issues/8134))
- **New Resource:** `alicloud_vpc_ipam_service` ([#8135](https://github.com/aliyun/terraform-provider-alicloud/issues/8135))
- **New Resource:** `alicloud_max_compute_role` ([#8143](https://github.com/aliyun/terraform-provider-alicloud/issues/8143))
- **New Resource:** `alicloud_max_compute_quota_plan` ([#8143](https://github.com/aliyun/terraform-provider-alicloud/issues/8143))
- **New Resource:** `alicloud_max_compute_quota_schedule` ([#8143](https://github.com/aliyun/terraform-provider-alicloud/issues/8143))
- **New Resource:** `alicloud_max_compute_role_user_attachment` ([#8145](https://github.com/aliyun/terraform-provider-alicloud/issues/8145))
- **New Resource:** `alicloud_max_compute_tunnel_quota_timer` ([#8145](https://github.com/aliyun/terraform-provider-alicloud/issues/8145))
- **New Resource:** `alicloud_esa_page` ([#8153](https://github.com/aliyun/terraform-provider-alicloud/issues/8153))
- **New Resource:** `alicloud_esa_list` ([#8153](https://github.com/aliyun/terraform-provider-alicloud/issues/8153))
- **New Resource:** `alicloud_esa_http_request_header_modification_rule` ([#8153](https://github.com/aliyun/terraform-provider-alicloud/issues/8153))
- **New Data Source:** `alicloud_kms_instances` ([#8158](https://github.com/aliyun/terraform-provider-alicloud/issues/8158))

ENHANCEMENTS:

- resource/alicloud_cr_ee_instance: Improves the invoking api method and supports refreshing credential automatically ([#8169](https://github.com/aliyun/terraform-provider-alicloud/issues/8169))
- resource/alicloud_alidns_instance: Improves the invoking api method and supports refreshing credential automatically; resource/alicloud_alidns_gtm_instance: Improves the invoking api method and supports refreshing credential automatically ([#8168](https://github.com/aliyun/terraform-provider-alicloud/issues/8168))
- resource/alicloud_kms_instance: Improves the invoking api method and supports refreshing credential automatically; data-source/alicloud_kms_instances: improves the invoking api method ([#8166](https://github.com/aliyun/terraform-provider-alicloud/issues/8166))
- resource/alicloud_db_instance: add new attributes:bursting_enabled and modify sql_collector_config_value. ([#8071](https://github.com/aliyun/terraform-provider-alicloud/issues/8071))
- resource/alicloud_resource_manager_control_policy_attachment: : Added retry strategy for error code. ([#8125](https://github.com/aliyun/terraform-provider-alicloud/issues/8125))
- resource/alicloud_alb_listener: add new attribute ca_certificates, ca_enabled, x_forwarded_for_config.x_forwarded_for_processing_mode; resource/alicloud_alb_server_group: add new attribute uch_config, connection_drain_config. ([#8127](https://github.com/aliyun/terraform-provider-alicloud/issues/8127))
- resource/alicloud_alb_load_balancer: add new attribute deletion_protection_config. ([#8129](https://github.com/aliyun/terraform-provider-alicloud/issues/8129))
- resource/alicloud_cen_transit_router_multicast_domain: Added retry strategy for error code IncorrectStatus.MulticastDomain, InvalidOperation.MulticastGroupExist; resource/alicloud_cen_transit_router_multicast_domain_peer_member: Added retry strategy for error code Operation.Blocking. ([#8131](https://github.com/aliyun/terraform-provider-alicloud/issues/8131))
- resource/alicloud_fcv3_function: add new attribute tags. ([#8136](https://github.com/aliyun/terraform-provider-alicloud/issues/8136))
- resource/alicloud_esa_rate_plan_instance: Support release instance. ([#8138](https://github.com/aliyun/terraform-provider-alicloud/issues/8138))
- resource/alicloud_vpc_ipam_ipam_pool: add new attribute resource_group_id. ([#8139](https://github.com/aliyun/terraform-provider-alicloud/issues/8139))
- resource/alicloud_vpc_ipam_ipam_scope: add new attribute resource_group_id. ([#8140](https://github.com/aliyun/terraform-provider-alicloud/issues/8140))
- resource/alicloud_vpc_ipam_ipam: Support add tag while create ipam. ([#8141](https://github.com/aliyun/terraform-provider-alicloud/issues/8141))
- resource/alicloud_schedulerx_app_group: Support modify monitor_config_json and monitor_contacts_json. ([#8142](https://github.com/aliyun/terraform-provider-alicloud/issues/8142))
- resource/alicloud_db_instance: modify sql_collector_config_value. ([#8144](https://github.com/aliyun/terraform-provider-alicloud/issues/8144))
- resource/alicloud_vpc_ipv4_cidr_block: add new attribute ipv4_ipam_pool_id, secondary_cidr_mask. ([#8146](https://github.com/aliyun/terraform-provider-alicloud/issues/8146))
- resource/alicloud_cen_transit_router_multicast_domain: Refactored the resource alicloud_cen_transit_router_multicast_domain; Added the field options, region_id. ([#8148](https://github.com/aliyun/terraform-provider-alicloud/issues/8148))
- resource/alicloud_dfs_file_system: Added the field region_id; Improved the testcase. ([#8152](https://github.com/aliyun/terraform-provider-alicloud/issues/8152))
- resource/alicloud_dfs_mount_point: Added the field region_id; Improved the testcase. ([#8154](https://github.com/aliyun/terraform-provider-alicloud/issues/8154))
- resource/alicloud_ecs_disk: Added retry strategy for error code LastTokenProcessing; Fixed the update error caused by field enable_auto_snapshot. ([#8156](https://github.com/aliyun/terraform-provider-alicloud/issues/8156))
- data-source/alicloud_ess_scaling_groups: add attributes of stop_instance_timeout, scaling_policy, enable_desired_capacity, monitor_group_id, system_suspended, removing_capacity, pending_capacity, stopped_capacity, spot_capacity, standby_capacity, protected_capacity, removing_wait_capacity, pending_wait_capacity, init_capacity, desired_capacity, max_instance_lifetime, multi_az_policy, group_type, resource_group_id, spot_instance_remedy, spot_instance_pools, on_demand_percentage_above_base_capacity, on_demand_base_capacity, spot_allocation_strategy, allocation_strategy and az_balance. ([#8091](https://github.com/aliyun/terraform-provider-alicloud/issues/8091))
- data-source/alicloud_ess_scaling_rules: add attributes of predictive_scaling_mode, initial_max_size, predictive_value_behavior, predictive_value_buffer, predictive_task_buffer_time, target_value and metric_name. ([#8133](https://github.com/aliyun/terraform-provider-alicloud/issues/8133))
- docs: Improved the document alb_server_groups. ([#8128](https://github.com/aliyun/terraform-provider-alicloud/issues/8128))
- docs: Add document for esa_list, esa_page and esa_http_request_header_modification_rule. ([#8157](https://github.com/aliyun/terraform-provider-alicloud/issues/8157))
- docs: Updates the example explorer button link. ([#8171](https://github.com/aliyun/terraform-provider-alicloud/issues/8171))

BUG FIXES:

- resource/alicloud_elasticsearch_instance: Fixes the renew issue on international account. ([#8170](https://github.com/aliyun/terraform-provider-alicloud/issues/8170))
- resource/alicloud_fc_custom_domain: Fixes the panic error when terraform plan. ([#8121](https://github.com/aliyun/terraform-provider-alicloud/issues/8121))
- resource/alicloud_mongodb_instance: Fixed the read error in field replica_sets. ([#8123](https://github.com/aliyun/terraform-provider-alicloud/issues/8123))
- resource/alicloud_log_project: Fix bug while api return policy with empty map. ([#8130](https://github.com/aliyun/terraform-provider-alicloud/issues/8130))
- resource/alicloud_adb_*: Fixed the read error caused by RegionId parameter. ([#8132](https://github.com/aliyun/terraform-provider-alicloud/issues/8132))
- resource/alicloud_dcdn_domain_config: Fixed the diff error caused by field function_args. ([#8149](https://github.com/aliyun/terraform-provider-alicloud/issues/8149))

## 1.241.0 (January 10, 2025)

- **New Resource:** `alicloud_hbr_cross_account` ([#8102](https://github.com/aliyun/terraform-provider-alicloud/issues/8102))
- **New Resource:** `alicloud_cloud_control_resource` ([#8109](https://github.com/aliyun/terraform-provider-alicloud/issues/8109))
- **New Resource:** `alicloud_data_works_di_alarm_rule` ([#8115](https://github.com/aliyun/terraform-provider-alicloud/issues/8115))
- **New Resource:** `alicloud_data_works_di_job` ([#8115](https://github.com/aliyun/terraform-provider-alicloud/issues/8115))
- **New Resource:** `alicloud_data_works_dw_resource_group` ([#8115](https://github.com/aliyun/terraform-provider-alicloud/issues/8115))
- **New Resource:** `alicloud_data_works_network` ([#8115](https://github.com/aliyun/terraform-provider-alicloud/issues/8115))
- **New Resource:** `alicloud_alb_load_balancer_access_log_config_attachment` ([#8116](https://github.com/aliyun/terraform-provider-alicloud/issues/8116))
- **New Data Source:** `alicloud_vpc_ipam_ipams` ([#8064](https://github.com/aliyun/terraform-provider-alicloud/issues/8064))
- **New Data Source:** `alicloud_vpc_ipam_ipam_pools` ([#8064](https://github.com/aliyun/terraform-provider-alicloud/issues/8064))
- **New Data Source:** `alicloud_vpc_ipam_ipam_pool_allocations` ([#8064](https://github.com/aliyun/terraform-provider-alicloud/issues/8064))
- **New Data Source:** `alicloud_vpc_ipam_ipam_pool_cidrs` ([#8068](https://github.com/aliyun/terraform-provider-alicloud/issues/8068))
- **New Data Source:** `alicloud_vpc_ipam_ipam_scopes` ([#8068](https://github.com/aliyun/terraform-provider-alicloud/issues/8068))
- **New Data Source:** `alicloud_cloud_control_prices` ([#8113](https://github.com/aliyun/terraform-provider-alicloud/issues/8113))
- **New Data Source:** `alicloud_cloud_control_products` ([#8113](https://github.com/aliyun/terraform-provider-alicloud/issues/8113))
- **New Data Source:** `alicloud_cloud_control_resource_types` ([#8113](https://github.com/aliyun/terraform-provider-alicloud/issues/8113))

ENHANCEMENTS:

- client: improves getting endpoints method for cas serivce. ([#8061](https://github.com/aliyun/terraform-provider-alicloud/issues/8061))
- client: Adds new method IsInternationalAccount used to invoking bss openapi. ([#8081](https://github.com/aliyun/terraform-provider-alicloud/issues/8081))
- client: Improves the cas endpoint setting method. ([#8094](https://github.com/aliyun/terraform-provider-alicloud/issues/8094))
- resource/alicloud_snat_entry: Refactored the resource alicloud_snat_entry; Added the field eip_affinity; Removed the ForceNew for field snat_ip. ([#8062](https://github.com/aliyun/terraform-provider-alicloud/issues/8062))
- resource/alicloud_alb_listener: Removed the idle_timeout, request_timeout enums limitation. ([#8063](https://github.com/aliyun/terraform-provider-alicloud/issues/8063))
- resource/alicloud_ecs_launch_template: Supports to setting default version number and output latest version number; data-source/alicloud_ecs_launch_templates: Improves the fetching logics. ([#8066](https://github.com/aliyun/terraform-provider-alicloud/issues/8066))
- resource/alicloud_oos_secret_parameter: add new attribute dkms_instance_id. ([#8067](https://github.com/aliyun/terraform-provider-alicloud/issues/8067))
- resource/alicloud_cdn_domain_new: Removes the limitation of domain_name. ([#8084](https://github.com/aliyun/terraform-provider-alicloud/issues/8084))
- resource/alicloud_amqp_instance: Improves the invoking api method and supports refreshing credential automatically. ([#8085](https://github.com/aliyun/terraform-provider-alicloud/issues/8085))
- resource/alicloud_fc_function: Adds new attribute function_arn. ([#8089](https://github.com/aliyun/terraform-provider-alicloud/issues/8089))
- resource/alicloud_bastionhost_instance: Improves the invoking api method and supports refreshing credential automatically; data-source/alicloud_bastionhost_instances: Adds new attribute storage and bandwidth. ([#8092](https://github.com/aliyun/terraform-provider-alicloud/issues/8092))
- resource/alicloud_cen_*: Added retry strategy for error code. ([#8093](https://github.com/aliyun/terraform-provider-alicloud/issues/8093))
- resource/alicloud_alb_ascript: add new attribute dry_run. ([#8095](https://github.com/aliyun/terraform-provider-alicloud/issues/8095))
- resource/alicloud_instance: Removed the ForceNew for field ipv6_addresses; Fixed the update errors caused by the number of tags exceeding 20. ([#8096](https://github.com/aliyun/terraform-provider-alicloud/issues/8096))
- resource/alicloud_ims_oidc_provider: Adds new attribute arn. ([#8099](https://github.com/aliyun/terraform-provider-alicloud/issues/8099))
- resource/alicloud_cs_managed_kubernetes: load_balancer_spec: remove default value; worker_vswitch_ids: mark as deprecated, use vswitch_ids instead; vswitch_ids: support create and update operation for control plane vswitches. ([#8100](https://github.com/aliyun/terraform-provider-alicloud/issues/8100))
- resource/alicloud_fcv2_function: Adds new attribute function_arn. ([#8103](https://github.com/aliyun/terraform-provider-alicloud/issues/8103))
- resource/alicloud_message_service_topic: Refactored the resource alicloud_message_service_topic; Added the field enable_logging, tags, create_time; Deprecated the field logging_enabled. ([#8104](https://github.com/aliyun/terraform-provider-alicloud/issues/8104))
- resource/alicloud_alikafka_instance: Added the field enable_auto_group, enable_auto_topic, default_topic_partition_num, vswitch_ids. ([#8108](https://github.com/aliyun/terraform-provider-alicloud/issues/8108))
- resource/alicloud_message_service_queue: Added the field tags. ([#8112](https://github.com/aliyun/terraform-provider-alicloud/issues/8112))
- resource/alicloud_mongodb_account: Support create sharding instance account. ([#8114](https://github.com/aliyun/terraform-provider-alicloud/issues/8114))
- resource/alicloud_cloud_monitor_service_basic_public: Supports international account. ([#8118](https://github.com/aliyun/terraform-provider-alicloud/issues/8118))
- data-source/alicloud_vpcs: Adds new attribute dhcp_options_set_id, dhcp_options_set_status and dns_hostname_status. ([#8079](https://github.com/aliyun/terraform-provider-alicloud/issues/8079))
- data-source/alicloud_event_bridge_service: Improves the invoking bss openapi method. ([#8082](https://github.com/aliyun/terraform-provider-alicloud/issues/8082))
- data-source/alicloud_fnf_service: Supports international account. ([#8086](https://github.com/aliyun/terraform-provider-alicloud/issues/8086))
- data-source/alicloud_edas_service: Supports international account. ([#8088](https://github.com/aliyun/terraform-provider-alicloud/issues/8088))
- data-source/alicloud_pvtz_service: Supports international account. ([#8090](https://github.com/aliyun/terraform-provider-alicloud/issues/8090))
- data-source/alicloud_oss_buckets: Improves the attribute schema tat; docs: Improves the arguments and attributes description and notes. ([#8105](https://github.com/aliyun/terraform-provider-alicloud/issues/8105))
- docs: specify security group for alicloud_ecs_network_interface. ([#8049](https://github.com/aliyun/terraform-provider-alicloud/issues/8049))
- docs: mark the resource alicloud_cen_instance_grant deprecated. ([#8073](https://github.com/aliyun/terraform-provider-alicloud/issues/8073))
- docs: improves the description of the resource aliclodu_sae_application argument sls_configs. ([#8075](https://github.com/aliyun/terraform-provider-alicloud/issues/8075))
- docs: Corrects the product introduce link of resource alicloud_sls_collection_policy. ([#8076](https://github.com/aliyun/terraform-provider-alicloud/issues/8076))
- docs: Removes the useless example code. ([#8080](https://github.com/aliyun/terraform-provider-alicloud/issues/8080))
- docs: Adds a new example for resource alicloud_sls_collection_policy. ([#8083](https://github.com/aliyun/terraform-provider-alicloud/issues/8083))
- docs: Improves the argument targets description of resource alicloud_cms_alarm. ([#8101](https://github.com/aliyun/terraform-provider-alicloud/issues/8101))
- docs: fix typo of alicloud_cs_managed_kubernetes_clusters and alicloud_cs_edge_kubernetes_clusters. ([#8107](https://github.com/aliyun/terraform-provider-alicloud/issues/8107))
- docs: Improves description for ccapi. ([#8111](https://github.com/aliyun/terraform-provider-alicloud/issues/8111))
- docs: Improves example for alb_load_balancer_access_log_config_attachment. ([#8117](https://github.com/aliyun/terraform-provider-alicloud/issues/8117))
- testcase: Fixed alicloud_ga_accelerator_spare_ip_attachment testcase. ([#8058](https://github.com/aliyun/terraform-provider-alicloud/issues/8058))
- testcase: Fixed alicloud_config_rule testcase. ([#8059](https://github.com/aliyun/terraform-provider-alicloud/issues/8059))
- testcase: Fixed ecs testcase. ([#8060](https://github.com/aliyun/terraform-provider-alicloud/issues/8060))

BUG FIXES:

- resource/alicloud_oss_*: Fixes the panic error while resposne is nil. ([#8070](https://github.com/aliyun/terraform-provider-alicloud/issues/8070))
- resource/alicloud_dcdn_waf_rule: Fixes the panic error when rateLimit is nil. ([#8069](https://github.com/aliyun/terraform-provider-alicloud/issues/8069))
- resource/alicloud_oss_*: Fixes the panic error while resposne is nil. ([#8070](https://github.com/aliyun/terraform-provider-alicloud/issues/8070))
- resource/alicloud_cloud_monitor_service_enterprise_public: Fixes the InvalidParameter when creating it. ([#8074](https://github.com/aliyun/terraform-provider-alicloud/issues/8074))
- resource/alicloud_dcdn_domain: Fixes the updating arguement scope does not working error. ([#8077](https://github.com/aliyun/terraform-provider-alicloud/issues/8077))
- resource/alicloud_oss_bucket: Fixes the panic error when not setting bucket name explicitly. ([#8078](https://github.com/aliyun/terraform-provider-alicloud/issues/8078))
- resource/alicloud_adb_db_cluster: Fixed the read error caused by RegionId parameter. ([#8097](https://github.com/aliyun/terraform-provider-alicloud/issues/8097))
- resource/alicloud_ecs_session_manager_status: Fixed the create, update error caused by state refresh. ([#8106](https://github.com/aliyun/terraform-provider-alicloud/issues/8106))
- resource/alicloud_nlb_load_balancer: Fix invalid value for private_ipv4_address. ([#8110](https://github.com/aliyun/terraform-provider-alicloud/issues/8110))
- data-source/alicloud_vpc_ipam_ipams: fix bug where names were not set. ([#8087](https://github.com/aliyun/terraform-provider-alicloud/issues/8087))

## 1.240.0 (December 30, 2024)

- **New Resource:** `alicloud_schedulerx_app_group` ([#8023](https://github.com/aliyun/terraform-provider-alicloud/issues/8023))
- **New Resource:** `alicloud_schedulerx_job` ([#8023](https://github.com/aliyun/terraform-provider-alicloud/issues/8023))
- **New Resource:** `alicloud_mongodb_private_srv_network_address` ([#8031](https://github.com/aliyun/terraform-provider-alicloud/issues/8031))
- **New Resource:** `alicloud_esa_record` ([#8037](https://github.com/aliyun/terraform-provider-alicloud/issues/8037))
- **New Resource:** `alicloud_apig_http_api` ([#8043](https://github.com/aliyun/terraform-provider-alicloud/issues/8043))
- **New Resource:** `alicloud_apig_gateway` ([#8045](https://github.com/aliyun/terraform-provider-alicloud/issues/8045))
- **New Resource:** `alicloud_apig_environment` ([#8047](https://github.com/aliyun/terraform-provider-alicloud/issues/8047))
- **New Resource:** `alicloud_oss_bucket_worm` ([#8050](https://github.com/aliyun/terraform-provider-alicloud/issues/8050))
- **New Resource:** `alicloud_oss_access_point` ([#8050](https://github.com/aliyun/terraform-provider-alicloud/issues/8050))

ENHANCEMENTS:

- client: Improves the method of setting endpoint; provider: add new parameter account_type to fix international account site issue. ([#7736](https://github.com/aliyun/terraform-provider-alicloud/issues/7736))
- client: corrects the getting cas endpoint method. ([#8055](https://github.com/aliyun/terraform-provider-alicloud/issues/8055))
- CloudFirewall: Improves the invoking cloud firewall api method and supports refreshing credential automatically. ([#7931](https://github.com/aliyun/terraform-provider-alicloud/issues/7931))
- WAF: Improves the invoking waf api method and supports refreshing credential automatically. ([#7959](https://github.com/aliyun/terraform-provider-alicloud/issues/7959))
- ESA: Improves the invoking esa api method and supports refreshing credential automatically. ([#7969](https://github.com/aliyun/terraform-provider-alicloud/issues/7969))
- Goverance: Improves the invoking goverance api method and supports refreshing credential automatically. ([#8005](https://github.com/aliyun/terraform-provider-alicloud/issues/8005))
- SDDP: Improves the invoking sddp api method and supports refreshing credential automatically. ([#8006](https://github.com/aliyun/terraform-provider-alicloud/issues/8006))
- SMS: Improves the invoking sms api method and supports refreshing credential automatically. ([#8007](https://github.com/aliyun/terraform-provider-alicloud/issues/8007))
- EcdUser: Improves the invoking ecd user api method and supports refreshing credential automatically. ([#8008](https://github.com/aliyun/terraform-provider-alicloud/issues/8008))
- RAM: Improves the invoking ram api method and supports refreshing credential automatically. ([#8009](https://github.com/aliyun/terraform-provider-alicloud/issues/8009))
- MscOpenSubscription: Improves the invoking MscOpenSubscription api method and supports refreshing credential automatically. ([#8010](https://github.com/aliyun/terraform-provider-alicloud/issues/8010))
- ResourceCenter: Improves the invoking resource center api method and supports refreshing credential automatically. ([#8011](https://github.com/aliyun/terraform-provider-alicloud/issues/8011))
- VpcPeer: Improves the invoking vpcpeer api method and supports refreshing credential automatically. ([#8012](https://github.com/aliyun/terraform-provider-alicloud/issues/8012))
- SSLCertificatesService: Improves the invoking cas api method and supports refreshing credential automatically. ([#8014](https://github.com/aliyun/terraform-provider-alicloud/issues/8014))
- Ga: Improves the invoking ga api method and supports refreshing credential automatically. ([#8015](https://github.com/aliyun/terraform-provider-alicloud/issues/8015))
- DCDN: Improves the invoking dcdn api method and supports refreshing credential automatically. ([#8017](https://github.com/aliyun/terraform-provider-alicloud/issues/8017))
- DdosCoo: Improves the invoking ddoscoo api method and supports refreshing credential automatically. ([#8018](https://github.com/aliyun/terraform-provider-alicloud/issues/8018))
- PrivateLink: Improves the invoking private link api method and supports refreshing credential automatically. ([#8019](https://github.com/aliyun/terraform-provider-alicloud/issues/8019))
- Redis: Improves the invoking redis api method and supports refreshing credential automatically. ([#8020](https://github.com/aliyun/terraform-provider-alicloud/issues/8020))
- ADB: Improves the invoking adb api method and supports refreshing credential automatically. ([#8022](https://github.com/aliyun/terraform-provider-alicloud/issues/8022))
- Live: Improves the invoking live api method and supports refreshing credential automatically. ([#8025](https://github.com/aliyun/terraform-provider-alicloud/issues/8025))
- Market: Improves the invoking market api method and supports refreshing credential automatically. ([#8026](https://github.com/aliyun/terraform-provider-alicloud/issues/8026))
- Config: Improves the invoking config api method and supports refreshing credential automatically. ([#8046](https://github.com/aliyun/terraform-provider-alicloud/issues/8046))
- resource/alicloud_db_instance: Support ModifyDBInstanceConfig and add new attributes tde_encryption_key, pg_bouncer_enabled and recovery_model. ([#7944](https://github.com/aliyun/terraform-provider-alicloud/issues/7944))
- resource/alicloud_resource_manager_shared_resource: Supported resource_type set to Snapshot. ([#8021](https://github.com/aliyun/terraform-provider-alicloud/issues/8021))
- resource/alicloud_schedulerx_namespace: add new attribute namespace_name, namespace_uid. ([#8023](https://github.com/aliyun/terraform-provider-alicloud/issues/8023))
- resource/alicloud_resource_manager_control_policy_attachment: : Added retry strategy for error code ConcurrentCallNotSupported. ([#8024](https://github.com/aliyun/terraform-provider-alicloud/issues/8024))
- resource/alicloud_ess_notification: add attribute of time_zone. ([#8027](https://github.com/aliyun/terraform-provider-alicloud/issues/8027))
- resource/alicloud_ess_scheduled_task: update launch_expiration_time range. ([#8028](https://github.com/aliyun/terraform-provider-alicloud/issues/8028))
- resource/alicloud_kms_key: Refactored the resource alicloud_kms_key; Added the field deletion_protection, deletion_protection_description. ([#8029](https://github.com/aliyun/terraform-provider-alicloud/issues/8029))
- resource/alicloud_mongodb_instance: add retry code while deleting instance. ([#8032](https://github.com/aliyun/terraform-provider-alicloud/issues/8032))
- resource/alicloud_nlb_listener_additional_certificate_attachment: refactoring implement and fix testcase. ([#8034](https://github.com/aliyun/terraform-provider-alicloud/issues/8034))
- resource/alicloud_cen_transit_router_multicast_domain_member: Added retry strategy for error code Operation.Blocking. ([#8036](https://github.com/aliyun/terraform-provider-alicloud/issues/8036))
- resource/alicloud_vpc_peer_connection: add new attribute link_type, region_id; resource/alicloud_vpc_peer_connection_accepter: add new attribute link_type, region_id. ([#8039](https://github.com/aliyun/terraform-provider-alicloud/issues/8039))
- resource/alicloud_cr_ee_instance: add new attribute instance_endpoints. ([#8040](https://github.com/aliyun/terraform-provider-alicloud/issues/8040))
- resource/alicloud_vpc: add new attribute dns_hostname_status, ipv4_cidr_mask, secondary_cidr_mask. ([#8042](https://github.com/aliyun/terraform-provider-alicloud/issues/8042))
- resource/alicloud_cr_ee_sync_rule: Refactored the resource alicloud_cr_ee_sync_rule; Added the field sync_rule_name, sync_trigger, target_user_id, repo_sync_rule_id, create_time, region_id; Deprecated the field name, rule_id. ([#8044](https://github.com/aliyun/terraform-provider-alicloud/issues/8044))
- resource/alicloud_oss_bucket_access_monitor: add wait for status while create and update opertion. ([#8051](https://github.com/aliyun/terraform-provider-alicloud/issues/8051))
- resource/alicloud_fcv3_trigger: mark source_arn as Computed. ([#8052](https://github.com/aliyun/terraform-provider-alicloud/issues/8052))
- resource/alicloud_oss_bucket_logging: add wait for status while create and update opertion. ([#8053](https://github.com/aliyun/terraform-provider-alicloud/issues/8053))
- data-source/alicloud_ess_scaling_configurations: support attribute of instance_pattern_info. ([#8004](https://github.com/aliyun/terraform-provider-alicloud/issues/8004))
- data-source/alicloud_ecs_disks: Removed the default value of the field enable_auto_snapshot; Improved the document. ([#8048](https://github.com/aliyun/terraform-provider-alicloud/issues/8048))
- docs: Describes new provider argument account_type. ([#8056](https://github.com/aliyun/terraform-provider-alicloud/issues/8056))

BUG FIXES:

- resource/alicloud_cloud_sso_access_configuration: Fixed the diff error caused by field permission_policies.permission_policy_document. ([#8041](https://github.com/aliyun/terraform-provider-alicloud/issues/8041))

## 1.239.0 (December 20, 2024)

- **New Resource:** `alicloud_express_connect_router_grant_association` ([#8000](https://github.com/aliyun/terraform-provider-alicloud/issues/8000))

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: added support strict_consistency. ([#7966](https://github.com/aliyun/terraform-provider-alicloud/issues/7966))
- resource/alicloud_ecs_snapshot: Refactored the resource alicloud_ecs_snapshot; Added the field create_time, region_id; Removed the ForceNew for field resource_group_id. ([#7973](https://github.com/aliyun/terraform-provider-alicloud/issues/7973))
- resource/alicloud_kvstore_backup_policy: Added retry strategy for error code IncorrectDBInstanceState, LockTimeout. ([#7983](https://github.com/aliyun/terraform-provider-alicloud/issues/7983))
- resource/alicloud_security_group: Refactored the resource alicloud_security_group; Added the field security_group_name, create_time; Deprecated the field name. ([#7987](https://github.com/aliyun/terraform-provider-alicloud/issues/7987))
- resource/alicloud_network_acl: Added retry strategy for error code. ([#7988](https://github.com/aliyun/terraform-provider-alicloud/issues/7988))
- resource/alicloud_instance: Added retry strategy for error code. ([#7989](https://github.com/aliyun/terraform-provider-alicloud/issues/7989))
- resource/alicloud_cen_inter_region_traffic_qos_queue: add retry for Operation.Blocking and IncorrectStatus.TrafficQosPolicy. ([#7990](https://github.com/aliyun/terraform-provider-alicloud/issues/7990))
- resource/alicloud_oos_execution: Ensure the resource status is success after creating it. ([#7991](https://github.com/aliyun/terraform-provider-alicloud/issues/7991))
- resource/alicloud_vpc_network_acl_attachment: add retry code while UnassociateNetworkAcl. ([#7993](https://github.com/aliyun/terraform-provider-alicloud/issues/7993))
- resource/alicloud_privatelink_vpc_endpoint_service: add new attribue address_ip_version. ([#7994](https://github.com/aliyun/terraform-provider-alicloud/issues/7994))
- resource/alicloud_alb_load_balancer: Improved the state refresh function AlbJobStateRefreshFunc; resource/alicloud_alb_listener: Fixed the update error caused by state refresh. ([#7995](https://github.com/aliyun/terraform-provider-alicloud/issues/7995))
- resource/alicloud_privatelink_vpc_endpoint_service_resource: support gwlb type. ([#7998](https://github.com/aliyun/terraform-provider-alicloud/issues/7998))
- resource/alicloud_redis_tair_instance: add new attribute param_no_loose_sentinel_password_free_commands. ([#7999](https://github.com/aliyun/terraform-provider-alicloud/issues/7999))
- resource/alicloud_privatelink_vpc_endpoint: add new attribute address_ip_version. ([#8001](https://github.com/aliyun/terraform-provider-alicloud/issues/8001))
- resource/alicloud_express_connect_router_grant_association: change ID fields. ([#8002](https://github.com/aliyun/terraform-provider-alicloud/issues/8002))
- data-source/alicloud_instance_types: Supports more attributes for eni. ([#7996](https://github.com/aliyun/terraform-provider-alicloud/issues/7996))
- testcase: testcase: add sweeper for vpcpeer. ([#7986](https://github.com/aliyun/terraform-provider-alicloud/issues/7986))
- testcase: Fixed alicloud_rocketmq_instance testcase. ([#7992](https://github.com/aliyun/terraform-provider-alicloud/issues/7992))
- testcase: Deprecated alicloud_ecd_ram_directory testcase. ([#7997](https://github.com/aliyun/terraform-provider-alicloud/issues/7997))

## 1.238.0 (December 16, 2024)

- **New Resource:** `alicloud_live_caster` ([#7974](https://github.com/aliyun/terraform-provider-alicloud/issues/7974))
- **New Resource:** `alicloud_vpc_ipam_ipam_pool_allocation` ([#7975](https://github.com/aliyun/terraform-provider-alicloud/issues/7975))
- **New Resource:** `alicloud_pai_service` ([#7978](https://github.com/aliyun/terraform-provider-alicloud/issues/7978))

ENHANCEMENTS:

- resource/alicloud_arms_dispatch_rule: add new attribute notify_template and data-source/alicloud_arms_dispatch_rules: add new attribute notify_template. ([#7909](https://github.com/aliyun/terraform-provider-alicloud/issues/7909))
- resource/alicloud_ess_scaling_configuration: add attribute custom_priorities. ([#7929](https://github.com/aliyun/terraform-provider-alicloud/issues/7929))
- resource/alicloud_ess_scaling_group: add attribute of stop_instance_timeout. ([#7945](https://github.com/aliyun/terraform-provider-alicloud/issues/7945))
- resource/alicloud_cen_private_zone: Improved alicloud_cen_private_zone testcase. ([#7963](https://github.com/aliyun/terraform-provider-alicloud/issues/7963))
- resource/alicloud_alb_rule: add retry code while creating rule. ([#7977](https://github.com/aliyun/terraform-provider-alicloud/issues/7977))
- docs: improve examples for oos, nas, alb, cen, cloud_sso. ([#7954](https://github.com/aliyun/terraform-provider-alicloud/issues/7954))
- docs: Deprecated resource alicloud_rdc_organization; Deprecated data source alicloud_rdc_organizations. ([#7964](https://github.com/aliyun/terraform-provider-alicloud/issues/7964))
- docs: Improves example for fcv3_trigger. ([#7968](https://github.com/aliyun/terraform-provider-alicloud/issues/7968))
- docs: Improves example for arms_dispatch_rules. ([#7979](https://github.com/aliyun/terraform-provider-alicloud/issues/7979))
- docs: improve examples for alicloud_config_rule. ([#7980](https://github.com/aliyun/terraform-provider-alicloud/issues/7980))
- testcase: Improves the init test client and using dingTalk to cleanup some instances before some specific testcases. ([#7957](https://github.com/aliyun/terraform-provider-alicloud/issues/7957))
- testcase: testcase: Fixed alicloud_ssl_certificates_service_certificate test case. ([#7958](https://github.com/aliyun/terraform-provider-alicloud/issues/7958))
- testcase: testcase: Fixed cen test case. ([#7961](https://github.com/aliyun/terraform-provider-alicloud/issues/7961))
- testcase: Fixed alicloud_kvstore_account testcase. ([#7971](https://github.com/aliyun/terraform-provider-alicloud/issues/7971))
- testcase: Deprecated alicloud_arms_remote_write, alicloud_arms_remote_writes testcase. ([#7972](https://github.com/aliyun/terraform-provider-alicloud/issues/7972))

BUG FIXES:

- resource/alicloud_kms_instance: fix bug while bind_vpcs.vpc_owner_id integer overflow. ([#7976](https://github.com/aliyun/terraform-provider-alicloud/issues/7976))

## 1.237.0 (December 06, 2024)

- **New Resource:** `alicloud_data_works_project_member` ([#7897](https://github.com/aliyun/terraform-provider-alicloud/issues/7897))
- **New Resource:** `alicloud_data_works_data_source` ([#7897](https://github.com/aliyun/terraform-provider-alicloud/issues/7897))
- **New Resource:** `alicloud_data_works_data_source_shared_rule` ([#7897](https://github.com/aliyun/terraform-provider-alicloud/issues/7897))
- **New Resource:** `alicloud_arms_alert_robot` ([#7898](https://github.com/aliyun/terraform-provider-alicloud/issues/7898))
- **New Resource:** `alicloud_oss_bucket_website` ([#7935](https://github.com/aliyun/terraform-provider-alicloud/issues/7935))
- **New Resource:** `alicloud_ecs_image_pipeline_execution` ([#7937](https://github.com/aliyun/terraform-provider-alicloud/issues/7937))
- **New Resource:** `alicloud_sls_oss_export_sink` ([#7946](https://github.com/aliyun/terraform-provider-alicloud/issues/7946))
- **New Data Source:** `alicloud_arms_alert_robots` ([#7898](https://github.com/aliyun/terraform-provider-alicloud/issues/7898))

ENHANCEMENTS:

- resource/alicloud_adb_db_cluster: support 16Core128GB for attribute elastic_io_resource_size. ([#7899](https://github.com/aliyun/terraform-provider-alicloud/issues/7899))
- resource/alicloud_ecs_key_pair: Refactored the resource alicloud_ecs_key_pair; Added the field create_time. ([#7932](https://github.com/aliyun/terraform-provider-alicloud/issues/7932))
- resource/alicloud_redis_tair_instance: add new attribute param_no_loose_sentinel_password_free_access. ([#7938](https://github.com/aliyun/terraform-provider-alicloud/issues/7938))
- resource/alicloud_instance: support attribute image_options.login_as_non_root. ([#7939](https://github.com/aliyun/terraform-provider-alicloud/issues/7939))
- resource/alicloud_ecs_disk: Refactored the resource alicloud_ecs_disk; Added the field bursting_enabled, multi_attach, provisioned_iops, create_time, region_id. ([#7943](https://github.com/aliyun/terraform-provider-alicloud/issues/7943))
- resource/alicloud_cs_autoscaling_config: support scaler_type. ([#7951](https://github.com/aliyun/terraform-provider-alicloud/issues/7951))
- resource/alicloud_polardb_cluster_endpoint: modify retry; docs: Improves description for cluster. ([#7952](https://github.com/aliyun/terraform-provider-alicloud/issues/7952))
- resource/alicloud_data_works_project: add new attributes dev_environment_enabled, dev_role_disabled, pai_task_enabled and etc. ([#7953](https://github.com/aliyun/terraform-provider-alicloud/issues/7953))
- resource/alicloud_governance_account: support modify account_tags. ([#7955](https://github.com/aliyun/terraform-provider-alicloud/issues/7955))
- data-source/alicloud_arms_dispatch_rules: add new attribute notify_start_time and notify_end_time; resource/alicloud_arms_dispatch_rule: add new attribute notify_start_time and notify_end_time. ([#7904](https://github.com/aliyun/terraform-provider-alicloud/issues/7904))
- docs: improve docs for alicloud_slb_attachment. ([#7940](https://github.com/aliyun/terraform-provider-alicloud/issues/7940))
- docs: Improves docs of resource alicloud_dcdn_domain and alicloud_cdn_domain_new. ([#7941](https://github.com/aliyun/terraform-provider-alicloud/issues/7941))
- docs: improve examples for alicloud_config_rule. ([#7942](https://github.com/aliyun/terraform-provider-alicloud/issues/7942))
- docs: Improves description for ecs_image_pipeline_execution. ([#7947](https://github.com/aliyun/terraform-provider-alicloud/issues/7947))
- docs: Improves description for vpc. ([#7948](https://github.com/aliyun/terraform-provider-alicloud/issues/7948))
- docs: Improves description for amrs. ([#7949](https://github.com/aliyun/terraform-provider-alicloud/issues/7949))
- testcase: Fixed ADBCluster test case. ([#7917](https://github.com/aliyun/terraform-provider-alicloud/issues/7917))
- testcase: Fix case for quotas_template_applications. ([#7930](https://github.com/aliyun/terraform-provider-alicloud/issues/7930))
- testcase: Fixed alicloud_nlb_security_policy test case. ([#7933](https://github.com/aliyun/terraform-provider-alicloud/issues/7933))
- testcase: Fixed alicloud_nlb_listener test case. ([#7934](https://github.com/aliyun/terraform-provider-alicloud/issues/7934))

BUG FIXES:

- resource/alicloud_sae_application: Fixed the diff error caused by field micro_registration. ([#7936](https://github.com/aliyun/terraform-provider-alicloud/issues/7936))

## 1.236.0 (November 29, 2024)

- **New Resource:** `alicloud_pai_workspace_dataset` ([#7915](https://github.com/aliyun/terraform-provider-alicloud/issues/7915))
- **New Resource:** `alicloud_pai_workspace_experiment` ([#7916](https://github.com/aliyun/terraform-provider-alicloud/issues/7916))
- **New Resource:** `alicloud_pai_workspace_datasetversion` ([#7920](https://github.com/aliyun/terraform-provider-alicloud/issues/7920))
- **New Resource:** `alicloud_pai_workspace_run` ([#7921](https://github.com/aliyun/terraform-provider-alicloud/issues/7921))
- **New Resource:** `alicloud_pai_workspace_code_source` ([#7923](https://github.com/aliyun/terraform-provider-alicloud/issues/7923))
- **New Data Source:** `alicloud_gwlb_zones` ([#7924](https://github.com/aliyun/terraform-provider-alicloud/issues/7924))

ENHANCEMENTS:

- resource/alicloud_ess_scaling_configuration: update internet_max_bandwidth_in import. ([#7873](https://github.com/aliyun/terraform-provider-alicloud/issues/7873))
- resource/alicloud_cs_kubernetes_node_pool: image_type support Ubuntu. ([#7879](https://github.com/aliyun/terraform-provider-alicloud/issues/7879))
- resource/alicloud_emrv2_cluster: support ack_config, spot_strategy in node_groups and deletion_protection in emr cluster. ([#7902](https://github.com/aliyun/terraform-provider-alicloud/issues/7902))
- resource/alicloud_nas_file_system: Refactored the resource alicloud_nas_file_system; Added the field create_time, recycle_bin, nfs_acl, resource_group_id, snapshot_id, status. ([#7903](https://github.com/aliyun/terraform-provider-alicloud/issues/7903))
- resource/alicloud_ess_scaling_rule: optimize query rule. ([#7910](https://github.com/aliyun/terraform-provider-alicloud/issues/7910))
- resource/alicloud_governance_account: support modify account_tags; data-source/alicloud_governance_baselines: fix bug while read ids. ([#7913](https://github.com/aliyun/terraform-provider-alicloud/issues/7913))
- resource/alicloud_cdn_domain_new: add new attribute env and support modify status. ([#7914](https://github.com/aliyun/terraform-provider-alicloud/issues/7914))
- resource/alicloud_ecs_auto_snapshot_policy: Refactored the resource alicloud_ecs_auto_snapshot_policy; Added the field auto_snapshot_policy_name, copy_encryption_configuration, resource_group_id, create_time, region_id; Deprecated the field name. ([#7918](https://github.com/aliyun/terraform-provider-alicloud/issues/7918))
- resource/alicloud_cdn_real_time_log_delivery: support modify logstore, project, sls_region and status. ([#7919](https://github.com/aliyun/terraform-provider-alicloud/issues/7919))
- data-source/alicloud_cen_flowlogs: add new attributes flow_log_version, interval, log_format_string etc. ([#7926](https://github.com/aliyun/terraform-provider-alicloud/issues/7926))
- docs: improved description for redis. ([#7900](https://github.com/aliyun/terraform-provider-alicloud/issues/7900))
- docs: fix cs_kubernetes_addon example. ([#7901](https://github.com/aliyun/terraform-provider-alicloud/issues/7901))
- docs: Fix invalid subcategory for PAI workspace. ([#7912](https://github.com/aliyun/terraform-provider-alicloud/issues/7912))
- docs: Improves description for gwlb. ([#7922](https://github.com/aliyun/terraform-provider-alicloud/issues/7922))
- docs: add available version of image_type for alicloud_cs_kubernetes_node_pool. ([#7927](https://github.com/aliyun/terraform-provider-alicloud/issues/7927))
- testcase: Fixed alicloud_ga_listener test case. ([#7905](https://github.com/aliyun/terraform-provider-alicloud/issues/7905))
- testcase: Fixed alicloud_ecd_ad_connector_directory test case. ([#7906](https://github.com/aliyun/terraform-provider-alicloud/issues/7906))
- testcase: Fixed alicloud_ecd_ad_connector_office_site test case. ([#7907](https://github.com/aliyun/terraform-provider-alicloud/issues/7907))

## 1.235.0 (November 21, 2024)

- **New Resource:** `alicloud_rds_custom_deployment_set` ([#7884](https://github.com/aliyun/terraform-provider-alicloud/issues/7884))
- **New Resource:** `alicloud_rds_custom` ([#7884](https://github.com/aliyun/terraform-provider-alicloud/issues/7884))

ENHANCEMENTS:

- client: Upgrades the credentials sdk to 1.4.3 and fixes the http proxy does not work issue. ([#7896](https://github.com/aliyun/terraform-provider-alicloud/issues/7896))
- service: Added retry strategy for redis resources. ([#7883](https://github.com/aliyun/terraform-provider-alicloud/issues/7883))
- resource/alicloud_cs_managed_kubernetes: remove ForceNew for resource_group_id. ([#7867](https://github.com/aliyun/terraform-provider-alicloud/issues/7867))
- resource/alicloud_ecs_image_component: add new component_version. ([#7869](https://github.com/aliyun/terraform-provider-alicloud/issues/7869))
- resource/alicloud_ess_scaling_configuration: add attribute network_interfaces. ([#7870](https://github.com/aliyun/terraform-provider-alicloud/issues/7870))
- resource/alicloud_ess_eci_scaling_configuration: update container_group_name constraint. ([#7871](https://github.com/aliyun/terraform-provider-alicloud/issues/7871))
- resource/alicloud_polardb_cluster: modify db_node_num range. ([#7872](https://github.com/aliyun/terraform-provider-alicloud/issues/7872))
- resource/alicloud_cr_ee_instance: add new attributes default_oss_bucket, image_scanner and resource_group_id. ([#7874](https://github.com/aliyun/terraform-provider-alicloud/issues/7874))
- resource/alicloud_kvstore_instance: add try for delete operation. ([#7876](https://github.com/aliyun/terraform-provider-alicloud/issues/7876))
- resource/alicloud_nat_gateway: Added the field icmp_reply_enabled, private_link_enabled, access_mode. ([#7877](https://github.com/aliyun/terraform-provider-alicloud/issues/7877))
- resource/alicloud_express_connect_router_vbr_child_instance: add new attribute description. ([#7878](https://github.com/aliyun/terraform-provider-alicloud/issues/7878))
- resource/alicloud_mongodb_instance: Added the field backup_retention_policy_on_cluster_deletion; resource/alicloud_mongodb_sharding_instance: Added the field backup_retention_policy_on_cluster_deletion. ([#7880](https://github.com/aliyun/terraform-provider-alicloud/issues/7880))
- resource/alicloud_vpn_gateway_vco_route: add new attribute overlay_mode. ([#7881](https://github.com/aliyun/terraform-provider-alicloud/issues/7881))
- resource/alicloud_cen_flowlog: add new attribute interval, log_format_string. ([#7886](https://github.com/aliyun/terraform-provider-alicloud/issues/7886))
- resource/alicloud_privatelink_vpc_endpoint_connection: add try code; resource/alicloud_privatelink_vpc_endpoint_service_resource: add new attribute region_id. ([#7887](https://github.com/aliyun/terraform-provider-alicloud/issues/7887))
- resource/alicloud_cen_transit_router_ecr_attachment: add retry code. ([#7888](https://github.com/aliyun/terraform-provider-alicloud/issues/7888))
- resource/alicloud_privatelink_vpc_endpoint_service: add new attribue region_id. ([#7889](https://github.com/aliyun/terraform-provider-alicloud/issues/7889))
- resource/alicloud_redis_tair_instance: add new attribute connection_string_prefix. ([#7891](https://github.com/aliyun/terraform-provider-alicloud/issues/7891))
- resource/alicloud_privatelink_vpc_endpoint*: add retry code. ([#7893](https://github.com/aliyun/terraform-provider-alicloud/issues/7893))
- resource/alicloud_kms_key: mark dkms_instance_id as Computed. ([#7894](https://github.com/aliyun/terraform-provider-alicloud/issues/7894))
- docs: Improved subcategory for Redis. ([#7875](https://github.com/aliyun/terraform-provider-alicloud/issues/7875))
- docs: adds endpoint key dmsenterprise for dms service. ([#7882](https://github.com/aliyun/terraform-provider-alicloud/issues/7882))
- docs: Improves description for oss_bucket_cname_token. ([#7890](https://github.com/aliyun/terraform-provider-alicloud/issues/7890))
- testcase: Fixed alicloud_dts_synchronization_job test case. ([#7885](https://github.com/aliyun/terraform-provider-alicloud/issues/7885))

## 1.234.0 (November 14, 2024)

- **New Resource:** `alicloud_vpc_ipam_ipam`. ([#7848](https://github.com/aliyun/terraform-provider-alicloud/issues/7848))
- **New Resource:** `alicloud_vpc_ipam_ipam_scope`. ([#7848](https://github.com/aliyun/terraform-provider-alicloud/issues/7848))
- **New Resource:** `alicloud_vpc_ipam_ipam_pool`. ([#7848](https://github.com/aliyun/terraform-provider-alicloud/issues/7848))
- **New Resource:** `alicloud_vpc_ipam_ipam_pool_cidr`. ([#7848](https://github.com/aliyun/terraform-provider-alicloud/issues/7848))
- **New Resource:** `alicloud_gwlb_load_balancer`. ([#7849](https://github.com/aliyun/terraform-provider-alicloud/issues/7849))
- **New Resource:** `alicloud_gwlb_server_group`. ([#7849](https://github.com/aliyun/terraform-provider-alicloud/issues/7849))
- **New Resource:** `alicloud_gwlb_listener`. ([#7849](https://github.com/aliyun/terraform-provider-alicloud/issues/7849))
- **New Resource:** `alicloud_oss_bucket_cname`. ([#7852](https://github.com/aliyun/terraform-provider-alicloud/issues/7852))
- **New Resource:** `alicloud_oss_bucket_cname_token`. ([#7852](https://github.com/aliyun/terraform-provider-alicloud/issues/7852))
- **New Resource:** `alicloud_esa_site`. ([#7854](https://github.com/aliyun/terraform-provider-alicloud/issues/7854))
- **New Resource:** `alicloud_esa_rate_plan_instance`. ([#7854](https://github.com/aliyun/terraform-provider-alicloud/issues/7854))

ENHANCEMENTS:

- client: Improved the old client of dds. ([#7850](https://github.com/aliyun/terraform-provider-alicloud/issues/7850))
- resource/alicloud_cloud_sso_access_configuration: Fixed the diff error caused by field permission_policies.permission_policy_document. ([#7845](https://github.com/aliyun/terraform-provider-alicloud/issues/7845))
- resource/alicloud_alikafka_instance: Added the field ssl_endpoint, domain_endpoint, ssl_domain_endpoint, sasl_domain_endpoint. ([#7846](https://github.com/aliyun/terraform-provider-alicloud/issues/7846))
- resource/alicloud_fcv3_function: add attributes code_size, function_arn and etc. ([#7855](https://github.com/aliyun/terraform-provider-alicloud/issues/7855))
- resource/alicloud_fcv3_trigger: add new attributes http_trigger, last_modified_time and target_arn. ([#7857](https://github.com/aliyun/terraform-provider-alicloud/issues/7857))
- resource/alicloud_fcv3_custom_domain: add new attributes account_id, api_version, last_modified_time and subdomain_count. ([#7858](https://github.com/aliyun/terraform-provider-alicloud/issues/7858))
- resource/alicloud_fcv3_alias: add new attribute last_modified_time. ([#7859](https://github.com/aliyun/terraform-provider-alicloud/issues/7859))
- resource/alicloud_fcv3_async_invoke_config: add new attribute function_arn and last_modified_time.  ([#7860](https://github.com/aliyun/terraform-provider-alicloud/issues/7860))
- resource/alicloud_fcv3_concurrency_config: add new attribute function_arn. ([#7861](https://github.com/aliyun/terraform-provider-alicloud/issues/7861))
- resource/alicloud_fcv3_function_version: add new attribute last_modified_time. ([#7862](https://github.com/aliyun/terraform-provider-alicloud/issues/7862))
- resource/alicloud_fcv3_layer_version: add new attribute code_size, layer_version_arn and public. ([#7863](https://github.com/aliyun/terraform-provider-alicloud/issues/7863))
- resource/alicloud_fcv3_provision_config: add new attributes current, current_error and function_arn. ([#7864](https://github.com/aliyun/terraform-provider-alicloud/issues/7864))
- docs: Improves description for quotas. ([#7865](https://github.com/aliyun/terraform-provider-alicloud/issues/7865))

## 1.233.1 (November 12, 2024)

ENHANCEMENTS:

- client: supports to set connectTimeout on assumeRole. ([#7810](https://github.com/aliyun/terraform-provider-alicloud/issues/7810))
- resource/alicloud_dbfs_snapshot: Removed the ForceNew for field snapshot_name, description; Improved alicloud_dbfs_snapshot testcase. ([#7814](https://github.com/aliyun/terraform-provider-alicloud/issues/7814))
- resource/alicloud_gpdb_instance: Added the field seg_disk_performance_level, serverless_mode, prod_type, data_share_status. ([#7816](https://github.com/aliyun/terraform-provider-alicloud/issues/7816))
- resource/alicloud_dbfs_instance_attachment: Improved alicloud_dbfs_instance_attachment testcase. ([#7819](https://github.com/aliyun/terraform-provider-alicloud/issues/7819))
- resource/alicloud_arms_environment: support sub types for ACK. ([#7820](https://github.com/aliyun/terraform-provider-alicloud/issues/7820))
- resource/alicloud_ess_scaling_configuration: update internet_max_bandwidth_in can modify. ([#7821](https://github.com/aliyun/terraform-provider-alicloud/issues/7821))
- resource/alicloud_redis_tair_instance: Added the field global_instance_id, src_db_instance_id, backup_id, recover_config_mode, intranet_bandwidth. ([#7829](https://github.com/aliyun/terraform-provider-alicloud/issues/7829))
- resource/alicloud_cen_transit_router_route_entry: add retry for 'InstanceStatus.NotSupport'. ([#7831](https://github.com/aliyun/terraform-provider-alicloud/issues/7831))
- resource/alicloud_kms_instance: add new attribute end_date. ([#7834](https://github.com/aliyun/terraform-provider-alicloud/issues/7834))
- resource/alicloud_redis_tair_instance: add new attribute modify_mode, param_no_loose_sentinel_enabled, param_repl_mode, param_semisync_repl_timeout, param_sentinel_compat_enable etc. ([#7837](https://github.com/aliyun/terraform-provider-alicloud/issues/7837))
- resource/alicloud_hbase_instance: Add cloud_essd_pl0. ([#7838](https://github.com/aliyun/terraform-provider-alicloud/issues/7838))
- resource/alicloud_governance_account: add new attribute account_tags. ([#7839](https://github.com/aliyun/terraform-provider-alicloud/issues/7839))
- resource/alicloud_redis_tair_instance: add new attribute architecture_type, connection_domain etc. ([#7843](https://github.com/aliyun/terraform-provider-alicloud/issues/7843))
- docs: fix examples for cms, fc, threat_detection. ([#7799](https://github.com/aliyun/terraform-provider-alicloud/issues/7799))
- docs: mark alicloud_cs_kubernetes_autoscaler, alicloud_arms_remote_write as deprecated. ([#7801](https://github.com/aliyun/terraform-provider-alicloud/issues/7801))
- docs: fix examples for alicloud_arms_prometheus_alert_rule. ([#7807](https://github.com/aliyun/terraform-provider-alicloud/issues/7807))
- docs: fix example for alicloud_vpn_gateway_vco_route. ([#7809](https://github.com/aliyun/terraform-provider-alicloud/issues/7809))
- docs: improve examples for alicloud_ga_additional_certificate and alicloud_ga_custom_routing_endpoint_traffic_policy. ([#7811](https://github.com/aliyun/terraform-provider-alicloud/issues/7811))
- docs: improve examples for cr. ([#7813](https://github.com/aliyun/terraform-provider-alicloud/issues/7813))
- docs: Fix invalid argument for ecs. ([#7815](https://github.com/aliyun/terraform-provider-alicloud/issues/7815))
- docs: improve examples for arms. ([#7830](https://github.com/aliyun/terraform-provider-alicloud/issues/7830))
- docs: Add version info for kms. ([#7842](https://github.com/aliyun/terraform-provider-alicloud/issues/7842))
- docs: Improved subcategory for NAS; Improved the document alicloud_redis_tair_instance. ([#7835](https://github.com/aliyun/terraform-provider-alicloud/issues/7835))
- testcase: fix testcase for resource/alicloud_polardb_cluster_endpoint, resource/alicloud_polardb_cluster, resource/alicloud_polardb_database, resource/alicloud_polardb_endpoint, resource/alicloud_polardb_global_database_network, resource/alicloud_polardb_primary_endpoint. ([#7805](https://github.com/aliyun/terraform-provider-alicloud/issues/7805))
- testcase: fix testcase for resource/alicloud_polardb_backup_policy, resource/alicloud_polardb_account_priviledge. ([#7812](https://github.com/aliyun/terraform-provider-alicloud/issues/7812))

BUG FIXES:

- resource/alicloud_cen_transit_router_vbr_attachment: Fixed the diff error caused by field resource_type; Improved alicloud_cen_transit_router_vbr_attachment testcase. ([#7808](https://github.com/aliyun/terraform-provider-alicloud/issues/7808))
- resource/alicloud_alb_load_balancer: Fixed the diff error caused by field bandwidth_package_id. ([#7833](https://github.com/aliyun/terraform-provider-alicloud/issues/7833))

## 1.233.0 (October 31, 2024)

- **New Resource:** `alicloud_pai_workspace_workspace` ([#7780](https://github.com/aliyun/terraform-provider-alicloud/issues/7780))
- **New Resource:** `alicloud_mse_nacos_config` ([#7796](https://github.com/aliyun/terraform-provider-alicloud/issues/7796))
- **New Data Source:** `alicloud_mse_nacos_configs` ([#7796](https://github.com/aliyun/terraform-provider-alicloud/issues/7796))

ENHANCEMENTS:

- client: Fixes the assume_role error caused by invalid sts endpoint. ([#7788](https://github.com/aliyun/terraform-provider-alicloud/issues/7788))
- resource/alicloud_polardb_cluster: modified support the enumeration value RecoverFromRecyclebin to creation_option. ([#7778](https://github.com/aliyun/terraform-provider-alicloud/issues/7778))
- resource/alicloud_vswitch: Added the field is_default; Changed the field vpc_id, cidr_block from Required to Optional; Supported for new action CreateDefaultVSwitch. ([#7781](https://github.com/aliyun/terraform-provider-alicloud/issues/7781))
- resource/alicloud_ess_scaling_configuration: update internet_max_bandwidth_in and fix TestAccAliCloudEssScalingConfiguration_Multi and TestAccAliCloudEssScalingConfiguration_Update testcase. ([#7787](https://github.com/aliyun/terraform-provider-alicloud/issues/7787))
- resource/alicloud_ess_scaling_group: add attribute of container_group_id, update health_check_type values range and supplement instance_id. ([#7789](https://github.com/aliyun/terraform-provider-alicloud/issues/7789))
- resource/alicloud_cloud_storage_gateway_gateway: Supported payment_type set to Subscription; Fixed the panic error caused by payment_type. ([#7790](https://github.com/aliyun/terraform-provider-alicloud/issues/7790))
- resource/alicloud_fcv3_async_invoke_config: Modify validation for max_async_event_age_in_seconds. ([#7793](https://github.com/aliyun/terraform-provider-alicloud/issues/7793))
- resource/alicloud_fcv3_function: Optimize update. ([#7795](https://github.com/aliyun/terraform-provider-alicloud/issues/7795))
- resource/alicloud_ecs_launch_template: Removed the internet_max_bandwidth_in, system_disk.size, system_disk_size enums limitation. ([#7797](https://github.com/aliyun/terraform-provider-alicloud/issues/7797))
- data-source/alicloud_kms_secrets: Improves the fetching secrets tags by setting tags or fetch_tags. ([#7791](https://github.com/aliyun/terraform-provider-alicloud/issues/7791))
- docs: improve the subcategory for ehpc. ([#7779](https://github.com/aliyun/terraform-provider-alicloud/issues/7779))
- docs: Fixed error link. ([#7784](https://github.com/aliyun/terraform-provider-alicloud/issues/7784))
- docs: fix typo for cs_managed_kubernetes and cs_serverless_kubernetes. ([#7798](https://github.com/aliyun/terraform-provider-alicloud/issues/7798))
- testcase: fix TestAccAliCloudEssAlbServerGroupAttachment_basic and TestAccAliCloudEssAlbServerGroupAttachment_nonForceAttach testcase. ([#7785](https://github.com/aliyun/terraform-provider-alicloud/issues/7785))
- testcase: fix TestAccAliCloudEssAlbServerGroupSuspendProcess testcase. ([#7786](https://github.com/aliyun/terraform-provider-alicloud/issues/7786))
- testcase: Improved alicloud_alb_load_balancer_security_group_attachment testcase. ([#7800](https://github.com/aliyun/terraform-provider-alicloud/issues/7800))

BUG FIXES:

- resource/alicloud_ocean_base_instance: Fixed the diff error caused by field instance_class. ([#7794](https://github.com/aliyun/terraform-provider-alicloud/issues/7794))

## 1.232.0 (October 25, 2024)

- **New Resource:** `alicloud_sls_collection_policy` ([#7727](https://github.com/aliyun/terraform-provider-alicloud/issues/7727))
- **New Resource:** `alicloud_gpdb_database` ([#7753](https://github.com/aliyun/terraform-provider-alicloud/issues/7753))

ENHANCEMENTS:

- client: Updates credential for supportting it refresh sts token automatically. ([#7715](https://github.com/aliyun/terraform-provider-alicloud/issues/7715))
- client: Improved dds client. ([#7719](https://github.com/aliyun/terraform-provider-alicloud/issues/7719))
- resource/alicloud_service_mesh_service_mesh: Add attributes related to Kiali. ([#7674](https://github.com/aliyun/terraform-provider-alicloud/issues/7674))
- resource/alicloud_eci_container_group: Support dns policy. ([#7682](https://github.com/aliyun/terraform-provider-alicloud/issues/7682))
- resource/alicloud_ess_eci_scaling_configuration: add attributes of cost_optimization, instance_family_level, security_context_sysctls.N.name, security_context_sysctls.N.value, dns_config_options.N.name, dns_config_options.N.value, empty_dir_volume_size_limit, empty_dir_volume_medium, config_file_volume_default_mode, host_path_volume_path, host_path_volume_type, config_file_volume_config_file_to_path.mode, container.N.volume_mounts.N.mount_propagation, container.N.volume_mounts.N.sub_path, init_container.N.volume_mounts.N.mount_propagation, init_container.N.volume_mounts.N.sub_path, container.N.tty and container.N.stdin. ([#7689](https://github.com/aliyun/terraform-provider-alicloud/issues/7689))
- resource/alicloud_ess_scaling_configuration: add security_enhancement_strategy, instance_description, system_disk_kms_key_id, spot_duration, system_disk_encrypt_algorithm, image_options_login_as_non_root, deletion_protection, system_disk_provisioned_iops and provisioned_iops of data_disk. ([#7691](https://github.com/aliyun/terraform-provider-alicloud/issues/7691))
- resource/alicloud_cloud_firewall_instance: Supported for new action CreateSlsLogDispatch, DescribeUserBuyVersion. ([#7717](https://github.com/aliyun/terraform-provider-alicloud/issues/7717))
- resource/alicloud_kvstore_instance: Supported for new action ModifyInstanceBandwidth. ([#7720](https://github.com/aliyun/terraform-provider-alicloud/issues/7720))
- resource/alicloud_polardb_cluster: modified support compress_storage. ([#7722](https://github.com/aliyun/terraform-provider-alicloud/issues/7722))
- resource/alicloud_polardb_cluster: modified support loose_xengine and loose_xengine_use_memory_pct. ([#7724](https://github.com/aliyun/terraform-provider-alicloud/issues/7724))
- resource/alicloud_instance: Added the field password_inherit, create_time, start_time, expired_time. ([#7728](https://github.com/aliyun/terraform-provider-alicloud/issues/7728))
- resource/alicloud_ga_endpoint_group: Added the field sub_address; Supported type set to ALB, NLB, ENI, OSS. ([#7730](https://github.com/aliyun/terraform-provider-alicloud/issues/7730))
- resource/alicloud_db_instance: Restoring the usage of a three node RDS. ([#7733](https://github.com/aliyun/terraform-provider-alicloud/issues/7733))
- resource/alicloud_ecs_launch_template: add new attribute http_endpoint, http_tokens and http_put_response_hop_limit; data-source/alicloud_ecs_launch_templates: add new attributes http_endpoint, http_tokens and http_put_response_hop_limit. ([#7735](https://github.com/aliyun/terraform-provider-alicloud/issues/7735))
- resource/alicloud_privatelink_vpc_endpoint_zone: add retry code for create and delete operation. ([#7743](https://github.com/aliyun/terraform-provider-alicloud/issues/7743))
- resource/alicloud_threat_detection_instance: add new attributes threat_analysis_flow, threat_analysis_sls_storage and threat_analysis_switch1. ([#7744](https://github.com/aliyun/terraform-provider-alicloud/issues/7744))
- resource/alicloud_privatelink_vpc_endpoint_service_user: add new attribute user_arn. ([#7747](https://github.com/aliyun/terraform-provider-alicloud/issues/7747))
- resource/alicloud_cloud_firewall_control_policy: Added the field domain_resolve_type, repeat_type, start_time, end_time, repeat_start_time, repeat_end_time, repeat_days, application_name_list, create_time. ([#7748](https://github.com/aliyun/terraform-provider-alicloud/issues/7748))
- resource/alicloud_privatelink_vpc_endpoint_service_resource: add retry code for delete operation. ([#7749](https://github.com/aliyun/terraform-provider-alicloud/issues/7749))
- resource/alicloud_gpdb_instance: Add computed tag for description. ([#7752](https://github.com/aliyun/terraform-provider-alicloud/issues/7752))
- resource/alicloud_instance: support cloud_essd_entry in data_disks' category. ([#7755](https://github.com/aliyun/terraform-provider-alicloud/issues/7755))
- resource/alicloud_ecs_key_pair: mark 'resource_group_id' as Computed. ([#7755](https://github.com/aliyun/terraform-provider-alicloud/issues/7755))
- resource/alicloud_snat_entry: add retry for CreateSnatEntry. ([#7760](https://github.com/aliyun/terraform-provider-alicloud/issues/7760))
- resource/alicloud_ecs_disk: Removed the ConflictsWith for encrypted, snapshot_id; Improved the document ecs_disk. ([#7764](https://github.com/aliyun/terraform-provider-alicloud/issues/7764))
- resource/alicloud_cs_managed_kubernetes: support operation_policy, update maintenance_window attributes, deprecated load_balancer_spec; resource/alicloud_cs_serverless_kubernetes: support operation_policy, maintenance_window; resource/alicloud_cs_kubernetes: deprecated load_balancer_spec. ([#7766](https://github.com/aliyun/terraform-provider-alicloud/issues/7766))
- resource/alicloud_amqp_instance: Mark max_eip_tps as Computed and improve doc. ([#7767](https://github.com/aliyun/terraform-provider-alicloud/issues/7767))
- resource/alicloud_amqp_instance: Mark max_eip_tps as Computed and improve doc. ([#7768](https://github.com/aliyun/terraform-provider-alicloud/issues/7768))
- resource/alicloud_cs_kubernetes_node_pool: support pre_user_data. ([#7769](https://github.com/aliyun/terraform-provider-alicloud/issues/7769))
- resource/alicloud_alb_rule: Added retry strategy for error code -21013. ([#7771](https://github.com/aliyun/terraform-provider-alicloud/issues/7771))
- resource/alicloud_cen_instance: Added the field resource_group_id; Improved alicloud_cen_instance testcase. ([#7772](https://github.com/aliyun/terraform-provider-alicloud/issues/7772))
- data-source/alicloud_mse_clusters: update datasource test and docs;resource/alicloud_mse_cluster: add new mse_version mse_serverless and connection_type single_eni; resource/alicloud_mse_engine_namespace: add new attribute cluster_id and update docs; data-source/alicloud_mse_engine_namespaces: add new attribute instance_id and update docs. ([#7671](https://github.com/aliyun/terraform-provider-alicloud/issues/7671))
- data-source/alicloud_mse_engine_namespaces: recover cluster_id forcenew. ([#7731](https://github.com/aliyun/terraform-provider-alicloud/issues/7731))
- data-source/alicloud_ssl_certificates_service_certificates: Added the field keyword; Deprecated the field lang; Updated action DescribeUserCertificateList to ListUserCertificateOrder to improve the read. ([#7741](https://github.com/aliyun/terraform-provider-alicloud/issues/7741))
- data-source/alicloud_privatelink_vpc_endpoint_services: support attribute tags. ([#7756](https://github.com/aliyun/terraform-provider-alicloud/issues/7756))
- data-source/alicloud_resource_manager_folders: Added retry strategy; Improved alicloud_resource_manager_folders testcase and document. ([#7763](https://github.com/aliyun/terraform-provider-alicloud/issues/7763))
- docs: Improves available version for service_mesh. ([#7721](https://github.com/aliyun/terraform-provider-alicloud/issues/7721))
- docs: add whitelist note for alicloud_dbfs_instance. ([#7742](https://github.com/aliyun/terraform-provider-alicloud/issues/7742))
- docs: Fixed invalid links; Improved subcategory for NAS. ([#7754](https://github.com/aliyun/terraform-provider-alicloud/issues/7754))
- docs: Fix invalid argument name for cs_serverless_kubernetes_clusters. ([#7765](https://github.com/aliyun/terraform-provider-alicloud/issues/7765))
- docs: Add dns policy version info for eci_container_group. ([#7777](https://github.com/aliyun/terraform-provider-alicloud/issues/7777))
- testcase: Add cases for sls_collection_policy. ([#7773](https://github.com/aliyun/terraform-provider-alicloud/issues/7773))
- testcase: Fix case for quotas_template_applications. ([#7774](https://github.com/aliyun/terraform-provider-alicloud/issues/7774))
- testcase: Fix case for fcv3_function. ([#7776](https://github.com/aliyun/terraform-provider-alicloud/issues/7776))

BUG FIXES:

- resource/alicloud_ecp_instance: Fixed the read error; Added the ForceNew for field eip_bandwidth, payment_type; Removed the ForceNew for field resolution; Improved alicloud_ecp_instance testcase. ([#7726](https://github.com/aliyun/terraform-provider-alicloud/issues/7726))
- resource/alicloud_hbr_policy_binding: resolve pagesize bug for hbr_policy_bingding. ([#7729](https://github.com/aliyun/terraform-provider-alicloud/issues/7729))
- resource/alicloud_privatelink_vpc_endpoint_zone: Silent error reporting while delete unexist instance. ([#7746](https://github.com/aliyun/terraform-provider-alicloud/issues/7746))
- resource/alicloud_eais_instance: Fixed the import error caused by field vswitch_id and security_group_id no value; Fixed the diff error caused by field instance_name. ([#7770](https://github.com/aliyun/terraform-provider-alicloud/issues/7770))

## 1.231.0 (September 27, 2024)

- **New Resource:** `alicloud_gpdb_streaming_job` ([#7699](https://github.com/aliyun/terraform-provider-alicloud/issues/7699))
- **New Resource:** `alicloud_gpdb_db_instance_ip_array` ([#7699](https://github.com/aliyun/terraform-provider-alicloud/issues/7699))
- **New Resource:** `alicloud_ess_server_group_attachment` ([#7707](https://github.com/aliyun/terraform-provider-alicloud/issues/7707))
- **New Data Source:** `alicloud_gpdb_log_backups` ([#7705](https://github.com/aliyun/terraform-provider-alicloud/issues/7705))
- **New Data Source:** `alicloud_gpdb_data_backups` ([#7710](https://github.com/aliyun/terraform-provider-alicloud/issues/7710))

ENHANCEMENTS:

- resource/alicloud_rocketmq_instance: add new attribute commodity_code, vpc_info.vswitches and support serverless instance type. ([#7590](https://github.com/aliyun/terraform-provider-alicloud/issues/7590))
- resource/alicloud_ess_alarm: add new attribute effective. ([#7610](https://github.com/aliyun/terraform-provider-alicloud/issues/7610))
- resource/alicloud_db_instance: SSL adds MySQL engine. ([#7644](https://github.com/aliyun/terraform-provider-alicloud/issues/7644))
- resource/alicloud_governance_account: Supports a new argument default_domain_name. ([#7672](https://github.com/aliyun/terraform-provider-alicloud/issues/7672))
- resource/alicloud_alb_acl: modify acl_name to optional. ([#7673](https://github.com/aliyun/terraform-provider-alicloud/issues/7673))
- resource/alicloud_ecs_snapshot: Removed the ForceNew for field retention_days; Deprecated the field instant_access, instant_access_retention_days; Improved alicloud_ecs_snapshot testcase. ([#7675](https://github.com/aliyun/terraform-provider-alicloud/issues/7675))
- resource/alicloud_vpc_peer_connection: add new attribute force_delete. ([#7680](https://github.com/aliyun/terraform-provider-alicloud/issues/7680))
- resource/alicloud_route_entry: Added the field description; Improved alicloud_route_entry testcase. ([#7684](https://github.com/aliyun/terraform-provider-alicloud/issues/7684))
- resource/alicloud_ess_scaling_group: prolong waiting delete time. ([#7685](https://github.com/aliyun/terraform-provider-alicloud/issues/7685))
- resource/alicloud_ddoscoo_domain_resource: add new attribute cert, cert_region and etc. ([#7686](https://github.com/aliyun/terraform-provider-alicloud/issues/7686))
- resource/alicloud_oss_bucket_https_config: adjust log output. ([#7688](https://github.com/aliyun/terraform-provider-alicloud/issues/7688))
- resource/alicloud_alb_health_check_template: Removed the health_check_template_name, health_check_host, health_check_path enums limitation. Improved alicloud_alb_health_check_template testcase. ([#7692](https://github.com/aliyun/terraform-provider-alicloud/issues/7692))
- resource/alicloud_cms_alarm: Supported comparison_operator set to ==. ([#7697](https://github.com/aliyun/terraform-provider-alicloud/issues/7697))
- resource/alicloud_gpdb_db_instance_plan: add new attribute scale_up, scale_down; resource/alicloud_gpdb_instance: add new attribute parameters. ([#7698](https://github.com/aliyun/terraform-provider-alicloud/issues/7698))
- resource/alicloud_vpc_peer_connection_accepter: add new attributes resource_group_id, force_delete; resource/alicloud_vpc_peer_connection: ignore resource not found err while deleting peer_connection. ([#7700](https://github.com/aliyun/terraform-provider-alicloud/issues/7700))
- resource/alicloud_ga_forwarding_rule: Added the field rule_condition_value; Supported rule_condition_type set to RequestHeader, Query, Method, Cookie, SourceIP. ([#7704](https://github.com/aliyun/terraform-provider-alicloud/issues/7704))
- data-source/alicloud_oos_secret_parameters: Added the field with_decryption, value. ([#7690](https://github.com/aliyun/terraform-provider-alicloud/issues/7690))
- docs: Add dualstack nlb scenario example. ([#7702](https://github.com/aliyun/terraform-provider-alicloud/issues/7702))
- docs: Improves link for tair. ([#7708](https://github.com/aliyun/terraform-provider-alicloud/issues/7708))
- testcase: Improved alicloud_config_rule testcase. ([#7677](https://github.com/aliyun/terraform-provider-alicloud/issues/7677))
- testcase: Improved alicloud_instance testcase. ([#7678](https://github.com/aliyun/terraform-provider-alicloud/issues/7678))
- testcase: Improved alicloud_ram_role_attachment testcase. ([#7681](https://github.com/aliyun/terraform-provider-alicloud/issues/7681))
- testcase: Improved alicloud_image_copy testcase. ([#7693](https://github.com/aliyun/terraform-provider-alicloud/issues/7693))
- testcase: Improved alicloud_image_export testcase. ([#7695](https://github.com/aliyun/terraform-provider-alicloud/issues/7695))
- testcase: fix testcase for fcv3_invoke_config. ([#7712](https://github.com/aliyun/terraform-provider-alicloud/issues/7712))

BUG FIXES:

- resource/alicloud_eci_container_group: Fix dns config options nil conversion exception. ([#7649](https://github.com/aliyun/terraform-provider-alicloud/issues/7649))
- resource/alicloud_eipanycast_anycast_eip_address_attachment: fix bug while creating with pop_locations. ([#7711](https://github.com/aliyun/terraform-provider-alicloud/issues/7711))

## 1.230.1 (September 13, 2024)

ENHANCEMENTS:

- resource/alicloud_ocean_base_instance: add new attribute cpu_arch, primary_instance and primary_region. ([#7628](https://github.com/aliyun/terraform-provider-alicloud/issues/7628))
- resource/alicloud_ens_instance: add new attribute auto_release_time, data_disk.*, key_pair_name and spot_strategy. ([#7635](https://github.com/aliyun/terraform-provider-alicloud/issues/7635))
- resource/alicloud_vpc_gateway_endpoint: add DiffSuppressFunc for attribute policy_document. ([#7645](https://github.com/aliyun/terraform-provider-alicloud/issues/7645))
- resource/alicloud_sag_qos_policy: improve attribute name in create function. ([#7646](https://github.com/aliyun/terraform-provider-alicloud/issues/7646))
- resource/alicloud_express_connect_physical_connection: Added the field period, pricing_cycle, order_id; Added the ForceNew for field port_type, redundant_physical_connection_id; Supported for new action ConfirmPhysicalConnection; Updated action EnablePhysicalConnection to CreatePhysicalConnectionOccupancyOrder to improve the update field status. ([#7651](https://github.com/aliyun/terraform-provider-alicloud/issues/7651))
- resource/alicloud_ecs_launch_template: Added the field device. ([#7652](https://github.com/aliyun/terraform-provider-alicloud/issues/7652))
- resource/alicloud_ddosbgp_ip: mark member_uid as computed. ([#7653](https://github.com/aliyun/terraform-provider-alicloud/issues/7653))
- resource/alicloud_mongodb_instance: Added the field enable_backup_log, log_backup_retention_period. ([#7656](https://github.com/aliyun/terraform-provider-alicloud/issues/7656))
- resource/alicloud_ga_endpoint_group: Added the field endpoint_protocol_version. ([#7658](https://github.com/aliyun/terraform-provider-alicloud/issues/7658))
- resource/alicloud_cen_traffic_marking_policy: add new attribute traffic_marking_policy_id, traffic_match_rules; resource/alicloud_cen_transit_router_vpc_attachment: add new attribute force_delete, transit_router_vpc_attachment_options. ([#7659](https://github.com/aliyun/terraform-provider-alicloud/issues/7659))
- resource/alicloud_polardb_cluster: improve add retry etc. ([#7660](https://github.com/aliyun/terraform-provider-alicloud/issues/7660))
- resource/alicloud_vpc_ipv6_gateway: add retry code for delete operation. ([#7663](https://github.com/aliyun/terraform-provider-alicloud/issues/7663))
- resource/alicloud_emrv2_cluster: Fixed increase emr cluster with auto renew. ([#7668](https://github.com/aliyun/terraform-provider-alicloud/issues/7668))
- resource/alicloud_nlb_load_balancer: Improves diff calculation for sub attributes of zone_mappings. ([#7665](https://github.com/aliyun/terraform-provider-alicloud/issues/7665))
- docs: improve the examples for amqp, cr, fc, service_mesh. ([#7654](https://github.com/aliyun/terraform-provider-alicloud/issues/7654))
- docs: Improves description of nlb resources. ([#7666](https://github.com/aliyun/terraform-provider-alicloud/issues/7666))
- testcase: improve the test for alicloud_instance; resource/alicloud_instance: improve DiffSuppressFunc for default value. ([#7633](https://github.com/aliyun/terraform-provider-alicloud/issues/7633))

BUG FIXES:

- resource/alicloud_nlb_server_group_server_attachment: fix bug while the attribute weight does not take effect when the value is zero. ([#7662](https://github.com/aliyun/terraform-provider-alicloud/issues/7662))

## 1.230.0 (September 5, 2024)

- **New Resource:** `alicloud_gpdb_hadoop_data_source` ([#7599](https://github.com/aliyun/terraform-provider-alicloud/issues/7599))
- **New Resource:** `alicloud_gpdb_jdbc_data_source` ([#7599](https://github.com/aliyun/terraform-provider-alicloud/issues/7599))
- **New Resource:** `alicloud_service_catalog_product` ([#7612](https://github.com/aliyun/terraform-provider-alicloud/issues/7612))
- **New Resource:** `alicloud_service_catalog_product_version` ([#7612](https://github.com/aliyun/terraform-provider-alicloud/issues/7612))
- **New Resource:** `alicloud_service_catalog_product_portfolio_association` ([#7612](https://github.com/aliyun/terraform-provider-alicloud/issues/7612))
- **New Resource:** `alicloud_service_catalog_principal_portfolio_association` ([#7612](https://github.com/aliyun/terraform-provider-alicloud/issues/7612))
- **New Resource:** `alicloud_fcv3_provision_config` ([#7634](https://github.com/aliyun/terraform-provider-alicloud/issues/7634))
- **New Resource:** `alicloud_fcv3_layer_version` ([#7634](https://github.com/aliyun/terraform-provider-alicloud/issues/7634))
- **New Resource:** `alicloud_fcv3_vpc_binding` ([#7634](https://github.com/aliyun/terraform-provider-alicloud/issues/7634))
- **New Resource:** `alicloud_quotas_template_service` ([#7640](https://github.com/aliyun/terraform-provider-alicloud/issues/7640))

ENHANCEMENTS:

- resource/alicloud_log_*: improve client protocol. ([#7574](https://github.com/aliyun/terraform-provider-alicloud/issues/7574))
- resource/alicloud_rds_db_proxy: add db_proxy_instance_type argument and improves the description. ([#7608](https://github.com/aliyun/terraform-provider-alicloud/issues/7608))
- resource/alicloud_service_catalog_portfolio: Improves code and document. ([#7612](https://github.com/aliyun/terraform-provider-alicloud/issues/7612))
- resource/alicloud_cen_transit_router_peer_attachment: Deprecated the field route_table_association_enabled, route_table_propagation_enable. ([#7614](https://github.com/aliyun/terraform-provider-alicloud/issues/7614))
- resource/alicloud_ddoscoo_port: add new attribute config. ([#7615](https://github.com/aliyun/terraform-provider-alicloud/issues/7615))
- resource/alicloud_hbr_policy: add new enum type for retention_rules.advanced_retention_type. ([#7616](https://github.com/aliyun/terraform-provider-alicloud/issues/7616))
- resource/alicloud_ens_load_balancer: add new attribute backend_servers. ([#7618](https://github.com/aliyun/terraform-provider-alicloud/issues/7618))
- resource/alicloud_adb_db_cluster: Added the field enable_ssl. ([#7619](https://github.com/aliyun/terraform-provider-alicloud/issues/7619))
- resource/alicloud_ecs_disk: improve error handle for ModifyDiskSpec. ([#7621](https://github.com/aliyun/terraform-provider-alicloud/issues/7621))
- resource/alicloud_hbr_policy_binding: add new attribute cross_account_role_name, cross_account_type and cross_account_user_id. ([#7622](https://github.com/aliyun/terraform-provider-alicloud/issues/7622))
- resource/alicloud_gpdb_account: add new attribute account_type, database_name. ([#7623](https://github.com/aliyun/terraform-provider-alicloud/issues/7623))
- resource/alicloud_gpdb_remote_adb_data_source: support update attribute user_name and user_password. ([#7625](https://github.com/aliyun/terraform-provider-alicloud/issues/7625))
- resource/alicloud_gpdb_db_resource_group: add new attribute role_list. ([#7627](https://github.com/aliyun/terraform-provider-alicloud/issues/7627))
- resource/alicloud_emrv2_cluster: supported auto renew with resize emr cluster. ([#7637](https://github.com/aliyun/terraform-provider-alicloud/issues/7637))
- data-source/alicloud_route_tables: support attribute route_table_type. ([#7609](https://github.com/aliyun/terraform-provider-alicloud/issues/7609))
- data-source/alicloud_ga_endpoint_group_ip_address_cidr_blocks: Added the field accelerator_id. ([#7631](https://github.com/aliyun/terraform-provider-alicloud/issues/7631))
- docs: Remove deprecated resource link section. ([#7624](https://github.com/aliyun/terraform-provider-alicloud/issues/7624))
- docs: improve the examples for actiontrail, arms, cen, cr. ([#7630](https://github.com/aliyun/terraform-provider-alicloud/issues/7630))
- docs: Improves type description for fcv3. ([#7641](https://github.com/aliyun/terraform-provider-alicloud/issues/7641))
- docs: Improves links. ([#7642](https://github.com/aliyun/terraform-provider-alicloud/issues/7642))
- docs: Improves the emr cluster disk category. ([#7643](https://github.com/aliyun/terraform-provider-alicloud/issues/7643))
- testcase: Specify region for testcases of resource alicloud_click_house_account to run. ([#7636](https://github.com/aliyun/terraform-provider-alicloud/issues/7636))

BUG FIXES:

- resource/alicloud_amqp_instance: fix bug while delete instance. ([#7611](https://github.com/aliyun/terraform-provider-alicloud/issues/7611))
- resource/alicloud_amqp_static_account: Fixed the create error caused by field secret_key. ([#7613](https://github.com/aliyun/terraform-provider-alicloud/issues/7613))
- resource/alicloud_cloud_firewall_nat_firewall: fix bug while creating nat_firewall. ([#7626](https://github.com/aliyun/terraform-provider-alicloud/issues/7626))
- data-source/alicloud_emrv2_clusters: fix wrong value ids. ([#7637](https://github.com/aliyun/terraform-provider-alicloud/issues/7637))

## 1.229.1 (August 28, 2024)

ENHANCEMENTS:

- resource/alicloud_cs_serverless_kubernetes: support modify cluster name and migrate cluster; add params custom_san, addon version and add param delete_options for delete operation; update vpc_id as Optional; deprecate load_balancer_spec, logging_type, sls_project_name; remove force_update, create_v2_cluster, vswitch_id. resource/alicloud_cs_managed_kubernetes: support update custom_san, refactor modifyCluster and output error message if deleteCluster fails. resource/alicloud_cs_kubernetes: refactor modifyCluster and output error message if deleteCluster fails. docs: improve code sample for alicloud_cs_kubernetes, alicloud_cs_serverless_kubernetes. ([#7524](https://github.com/aliyun/terraform-provider-alicloud/issues/7524))
- resource/alicloud_db_backup_policy: add backup_priority,enable_increment_data_backup,log_backup_local_retention_number,backup_method argument.resource/alicloud_db_instance: Example Change the instance release time. ([#7549](https://github.com/aliyun/terraform-provider-alicloud/issues/7549))
- resource/alicloud_kvstore_instance: Improved update delay time. ([#7560](https://github.com/aliyun/terraform-provider-alicloud/issues/7560))
- alicloud/service_alicloud_polardb: modified loose_polar_log_bin compatible with mysql5.6. ([#7566](https://github.com/aliyun/terraform-provider-alicloud/issues/7566))
- resource/alicloud_cr_ee_namespace: Removed the name enums limitation; Added retry strategy. ([#7571](https://github.com/aliyun/terraform-provider-alicloud/issues/7571))
- resource/alicloud_cdn_domain_config: Added retry strategy for error code ServiceBusy. ([#7572](https://github.com/aliyun/terraform-provider-alicloud/issues/7572))
- resource/alicloud_polardb_cluster: modified parameters provisioned_iops and imporved storage_type; resource/alicloud_polardb_cluster_test: modified parameters provisioned_iops; docs: modified polardb_cluster parameters. ([#7575](https://github.com/aliyun/terraform-provider-alicloud/issues/7575))
- resource/alicloud_cr_ee_repo: Removed the namespace, name, summary, detail enums limitation. ([#7576](https://github.com/aliyun/terraform-provider-alicloud/issues/7576))
- resource/alicloud_ssl_certificates_service_certificate: Removed the certificate_name, name enums limitation. ([#7583](https://github.com/aliyun/terraform-provider-alicloud/issues/7583))
- resource/alicloud_slb_listener: Supported tls_cipher_policy set to tls_cipher_policy_1_2_strict_with_1_3. ([#7591](https://github.com/aliyun/terraform-provider-alicloud/issues/7591))
- resource/alicloud_db_instance: add tde_status disabled status. ([#7594](https://github.com/aliyun/terraform-provider-alicloud/issues/7594))
- resource/alicloud_cr_ee_sync_rule: Removed the namespace_name, target_namespace_name, repo_name, target_repo_name enums limitation; Added retry strategy. ([#7595](https://github.com/aliyun/terraform-provider-alicloud/issues/7595))
- resource/alicloud_amqp_instance: add resource not found code. ([#7604](https://github.com/aliyun/terraform-provider-alicloud/issues/7604))
- data-source/alicloud_cen_transit_router_route_tables: support type filter. ([#7598](https://github.com/aliyun/terraform-provider-alicloud/issues/7598))
- docs: deprecate the product Brain Industrial. ([#7580](https://github.com/aliyun/terraform-provider-alicloud/issues/7580))
- docs: modified polardb_cluster support pg serverless. ([#7582](https://github.com/aliyun/terraform-provider-alicloud/issues/7582))
- docs: Improved the document cas_certificate. ([#7584](https://github.com/aliyun/terraform-provider-alicloud/issues/7584))
- docs: Supports link to explorer. ([#7585](https://github.com/aliyun/terraform-provider-alicloud/issues/7585))
- docs: Example change the document version number. ([#7586](https://github.com/aliyun/terraform-provider-alicloud/issues/7586))
- docs: Improve link section to explorer. ([#7589](https://github.com/aliyun/terraform-provider-alicloud/issues/7589))
- docs: db_database improves the description of attributes. ([#7592](https://github.com/aliyun/terraform-provider-alicloud/issues/7592))
- docs: remove deprecated attributes in examples. ([#7593](https://github.com/aliyun/terraform-provider-alicloud/issues/7593))
- docs: Improves subcategory for ens. ([#7600](https://github.com/aliyun/terraform-provider-alicloud/issues/7600))
- docs: improve subcategory for Ehpc. ([#7603](https://github.com/aliyun/terraform-provider-alicloud/issues/7603))
- docs: update version info for cs. ([#7605](https://github.com/aliyun/terraform-provider-alicloud/issues/7605))
- docs: Improves link sections. ([#7607](https://github.com/aliyun/terraform-provider-alicloud/issues/7607))

BUG FIXES:

- resource/alicloud_db_instance: Fix tde_status cannot be displayed. ([#7562](https://github.com/aliyun/terraform-provider-alicloud/issues/7562))
- resource/alicloud_db_instance: Fix set server_cert and client_ca_cert is sensitive. ([#7581](https://github.com/aliyun/terraform-provider-alicloud/issues/7581))
- resource/alicloud_adb_db_cluster: Fixed the create error caused by field elastic_io_resource_size, disk_performance_level. ([#7596](https://github.com/aliyun/terraform-provider-alicloud/issues/7596))
- resource/alicloud_mongodb_instance: Fixed the read error caused by error code SingleNodeNotSupport. ([#7602](https://github.com/aliyun/terraform-provider-alicloud/issues/7602))

## 1.229.0 (August 21, 2024)

- **New Resource:** `alicloud_selectdb_db_cluster` ([#7537](https://github.com/aliyun/terraform-provider-alicloud/issues/7537))
- **New Resource:** `alicloud_selectdb_db_instance` ([#7537](https://github.com/aliyun/terraform-provider-alicloud/issues/7537))
- **New Resource:** `alicloud_data_works_project` ([#7568](https://github.com/aliyun/terraform-provider-alicloud/issues/7568))
- **New Data Source:** `alicloud_selectdb_db_clusters` ([#7537](https://github.com/aliyun/terraform-provider-alicloud/issues/7537))
- **New Data Source:** `alicloud_selectdb_db_instances` ([#7537](https://github.com/aliyun/terraform-provider-alicloud/issues/7537))

ENHANCEMENTS:

- resource/alicloud_elasticsearch_instance: elasticsearch support warm node and kibana private network. ([#7530](https://github.com/aliyun/terraform-provider-alicloud/issues/7530))
- resource/alicloud_rds_backup: improves the description of attributes. ([#7552](https://github.com/aliyun/terraform-provider-alicloud/issues/7552))
- resource_alicloud_ots_table: support trust proxy header. ([#7554](https://github.com/aliyun/terraform-provider-alicloud/issues/7554))
- resource/alicloud_mongodb_instance: Added the field provisioned_iops; Supported storage_type set to cloud_auto; Removed the ForceNew for field storage_type; Supported for new action ModifyDBInstanceDiskType. ([#7559](https://github.com/aliyun/terraform-provider-alicloud/issues/7559))
- resource/alicloud_mongodb_sharding_instance: Added the field provisioned_iops; Supported storage_type set to cloud_auto; Removed the ForceNew for field storage_type; Supported for new action ModifyDBInstanceDiskType. ([#7563](https://github.com/aliyun/terraform-provider-alicloud/issues/7563))
- resource/alicloud_log_store: add new attribute infrequent_access_ttl. ([#7569](https://github.com/aliyun/terraform-provider-alicloud/issues/7569))
- resource/alicloud_cs_kubernetes_node_pool: support auto_format, file_system, mount_target for data_disks. ([#7577](https://github.com/aliyun/terraform-provider-alicloud/issues/7577))
- docs: Improved the description of service_version and config fields in alikafka_instance. ([#7553](https://github.com/aliyun/terraform-provider-alicloud/issues/7553))
- docs: Update elasticsearch document for warm node. ([#7558](https://github.com/aliyun/terraform-provider-alicloud/issues/7558))
- docs: Adds a note for argument to avoid forces replacement changes. ([#7561](https://github.com/aliyun/terraform-provider-alicloud/issues/7561))

BUG FIXES:

- resource/alicloud_mongodb_sharding_network_private_address: Fixed the read invalid error caused by zone_id. ([#7550](https://github.com/aliyun/terraform-provider-alicloud/issues/7550))
- resource/alicloud_instance: Fixed the create bug when only creating a primary networkInterface. ([#7565](https://github.com/aliyun/terraform-provider-alicloud/issues/7565))
- resource/alicloud_nlb_load_balancer: fix bug while missing dns_name and load_balancer_business_status. ([#7578](https://github.com/aliyun/terraform-provider-alicloud/issues/7578))

## 1.228.0 (August 08, 2024)

- **New Resource:** `alicloud_aligreen_audit_callback` ([#7500](https://github.com/aliyun/terraform-provider-alicloud/issues/7500))
- **New Resource:** `alicloud_aligreen_biz_type` ([#7500](https://github.com/aliyun/terraform-provider-alicloud/issues/7500))
- **New Resource:** `alicloud_aligreen_callback` ([#7500](https://github.com/aliyun/terraform-provider-alicloud/issues/7500))
- **New Resource:** `alicloud_aligreen_image_lib` ([#7500](https://github.com/aliyun/terraform-provider-alicloud/issues/7500))
- **New Resource:** `alicloud_aligreen_oss_stock_task` ([#7513](https://github.com/aliyun/terraform-provider-alicloud/issues/7513))
- **New Resource:** `alicloud_aligreen_keyword_lib` ([#7513](https://github.com/aliyun/terraform-provider-alicloud/issues/7513))
- **New Resource:** `alicloud_api_gateway_acl_entry_attachment` ([#7505](https://github.com/aliyun/terraform-provider-alicloud/issues/7505))
- **New Resource:** `alicloud_api_gateway_instance_acl_attachment` ([#7505](https://github.com/aliyun/terraform-provider-alicloud/issues/7505))
- **New Resource:** `alicloud_cloud_firewall_vpc_cen_tr_firewall` ([#7511](https://github.com/aliyun/terraform-provider-alicloud/issues/7511))
- **New Resource:** `alicloud_fcv3_function` ([#7518](https://github.com/aliyun/terraform-provider-alicloud/issues/7518))
- **New Resource:** `alicloud_fcv3_custom_domain` ([#7518](https://github.com/aliyun/terraform-provider-alicloud/issues/7518))
- **New Resource:** `alicloud_governance_account` ([#7534](https://github.com/aliyun/terraform-provider-alicloud/pull/7534))
- **New Resource:** `alicloud_governance_baseline` ([#7534](https://github.com/aliyun/terraform-provider-alicloud/pull/7534))
- **New Resource:** `alicloud_fcv3_alias` ([#7538](https://github.com/aliyun/terraform-provider-alicloud/pull/7538))
- **New Resource:** `alicloud_fcv3_async_invoke_config` ([#7538](https://github.com/aliyun/terraform-provider-alicloud/pull/7538))
- **New Resource:** `alicloud_fcv3_concurrency_config` ([#7538](https://github.com/aliyun/terraform-provider-alicloud/pull/7538))
- **New Resource:** `alicloud_fcv3_trigger` ([#7538](https://github.com/aliyun/terraform-provider-alicloud/pull/7538))
- **New Resource:** `alicloud_fcv3_function_version` ([#7544](https://github.com/aliyun/terraform-provider-alicloud/pull/7544))
- **New Data Source:** `alicloud_governance_baselines` ([#7534](https://github.com/aliyun/terraform-provider-alicloud/pull/7534))

ENHANCEMENTS:

- provider: standardizs environment variable names, including credentials and region. ([#7520](https://github.com/aliyun/terraform-provider-alicloud/issues/7520))
- provider: Improves fetching mse endpoints path. ([#7539](https://github.com/aliyun/terraform-provider-alicloud/issues/7539))
- resource/alicloud_db_instance: Add create instance private ip address field. ([#7366](https://github.com/aliyun/terraform-provider-alicloud/issues/7366))
- resource/alicloud_ram_login_profile: modify attribute mfa_bind_required as computed, remove the default value. ([#7452](https://github.com/aliyun/terraform-provider-alicloud/issues/7452))
- resource/alicloud_kvstore_instance: Added the field is_auto_upgrade_open; Updated action TransformToPrePaid to TransformInstanceChargeType to improve the update field payment_type. ([#7460](https://github.com/aliyun/terraform-provider-alicloud/issues/7460))
- resource/alicloud_click_house_db_cluster: Added support for creating multi-zone DBCluster. ([#7482](https://github.com/aliyun/terraform-provider-alicloud/issues/7482))
- resource/alicloud_cms_metric_rule_template: Removed the category enums limitation; Improved alicloud_cms_metric_rule_template testcase and document. ([#7483](https://github.com/aliyun/terraform-provider-alicloud/issues/7483))
- resource/alicloud_ecs_launch_template: Improved the validation limitation for the field instance_name. ([#7484](https://github.com/aliyun/terraform-provider-alicloud/issues/7484))
- resource/alicloud_ess_scaling_group: support health_check_types and instance_id. ([#7485](https://github.com/aliyun/terraform-provider-alicloud/issues/7485))
- resource/alicloud_cs_kubernetes_addon: improves the resource not found checking for the error code AddonNotFound, ErrorClusterNotFound; resource/alicloud_cs_kubernetes_node_pool: improves the resource not found checking for the error code ErrorClusterNotFound. ([#7489](https://github.com/aliyun/terraform-provider-alicloud/issues/7489))
- resource/alicloud_cen_vbr_health_check: mark health_check_source_ip as computed; resource/alicloud_vpc_bgp_peer: mark peer_ip_address as computed; resource/alicloud_vpc_bgp_group: add retry for 'DependencyViolation.BgpPeer'. ([#7494](https://github.com/aliyun/terraform-provider-alicloud/issues/7494))
- resource/alicloud_api_gateway_instance: Support vpc integration instance; resource/alicloud_api_gateway_group: Add new attribute base_path; resource/alicloud_api_gateway_api: Add new attributes content_type_category, content_type_value, vpc_scheme. ([#7504](https://github.com/aliyun/terraform-provider-alicloud/issues/7504))
- resource/alicloud_api_gateway_access_control_list: Deprecate attribute acl_entrys. ([#7505](https://github.com/aliyun/terraform-provider-alicloud/issues/7505))
- resource/alicloud_config_delivery: Supports resource snapshots for SLS channel; resource/alicloud_config_aggregate_delivery: Supports resource snapshots for SLS channel. ([#7508](https://github.com/aliyun/terraform-provider-alicloud/issues/7508))
- resource/alicloud_rds_account: Improves the description of attributes. ([#7510](https://github.com/aliyun/terraform-provider-alicloud/issues/7510))
- resource/alicloud_alb_listener_acl_attachment: add retry for DissociateAclsFromListener. ([#7516](https://github.com/aliyun/terraform-provider-alicloud/issues/7516))
- resource/alicloud_cms_alarm: Added the field composite_expression. ([#7532](https://github.com/aliyun/terraform-provider-alicloud/issues/7532))
- data-source/alicloud_ecs_network_interfaces: add attribute ipv6_sets. ([#7454](https://github.com/aliyun/terraform-provider-alicloud/issues/7454))
- data-source/alicloud_oss_buckets: Improves the error message. ([#7493](https://github.com/aliyun/terraform-provider-alicloud/issues/7493))
- data-source/alicloud_maxcompute_projects: Improves codes and document. ([#7509](https://github.com/aliyun/terraform-provider-alicloud/issues/7509))
- docs: mark resource alicloud_havip as deprecated, improve examples. ([#7427](https://github.com/aliyun/terraform-provider-alicloud/issues/7427))
- docs: Imporved targets parameter description for cms_alarm. ([#7428](https://github.com/aliyun/terraform-provider-alicloud/issues/7428))
- docs: Imporved polardb_cluster examples. ([#7481](https://github.com/aliyun/terraform-provider-alicloud/issues/7481))
- docs: Corrects the resource alicloud_maxcompute_project docs. ([#7498](https://github.com/aliyun/terraform-provider-alicloud/issues/7498))
- docs: Improves subcategory for maxcompute datasource. ([#7507](https://github.com/aliyun/terraform-provider-alicloud/issues/7507))
- docs: fix examples for alb, rds, dbfs. ([#7516](https://github.com/aliyun/terraform-provider-alicloud/issues/7516))
- docs: Deprecated resource alicloud_arms_remote_write. ([#7525](https://github.com/aliyun/terraform-provider-alicloud/issues/7525))
- docs: Corrects the invalid arguement enable_details. ([#7529](https://github.com/aliyun/terraform-provider-alicloud/issues/7529))
- docs: Corrects VSwitch spelling to vSwitch. ([#7533](https://github.com/aliyun/terraform-provider-alicloud/issues/7533))
- docs: Improves description for governance_baseline. ([#7540](https://github.com/aliyun/terraform-provider-alicloud/issues/7540))
- docs: Update subcategory of fcv2_function. ([#7541](https://github.com/aliyun/terraform-provider-alicloud/issues/7541))
- docs: Improved description for fcv3. ([#7543](https://github.com/aliyun/terraform-provider-alicloud/issues/7543))
- testcase: using sts credential to running integration test. ([#7492](https://github.com/aliyun/terraform-provider-alicloud/issues/7492))

BUG FIXES:

- provider: Improves getting provider schema value method. ([#7548](https://github.com/aliyun/terraform-provider-alicloud/issues/7548))
- resource/alicloud_alb_load_balancer: Fixed the update error caused by field zone_mappings. ([#7477](https://github.com/aliyun/terraform-provider-alicloud/issues/7477))
- resource/alicloud_cloud_firewall_control_policy: Fixed the update bug in field dest_port_group. ([#7486](https://github.com/aliyun/terraform-provider-alicloud/issues/7486))
- resource/alicloud_amqp_binding: Fixed the read error. ([#7497](https://github.com/aliyun/terraform-provider-alicloud/issues/7497))
- resource/alicloud_cms_dynamic_tag_group: Fixed the read error in field contact_group_list, template_id_list. ([#7517](https://github.com/aliyun/terraform-provider-alicloud/issues/7517))
- resource/alicloud_ram_role: Fixed the delete error caused by name of PolicyName attribute. ([#7519](https://github.com/aliyun/terraform-provider-alicloud/issues/7519))
- resource/alicloud_fcv2_function: add retry code for delete operation. ([#7536](https://github.com/aliyun/terraform-provider-alicloud/issues/7536))
- data-source/alicloud_maxcompute_projects: read properties from get api. ([#7545](https://github.com/aliyun/terraform-provider-alicloud/issues/7545))

## 1.227.1 (July 23, 2024)

ENHANCEMENTS:

- resource/alicloud_cloud_firewall_control_policy_order: Improved alicloud_cloud_firewall_control_policy_order testcase. ([#7440](https://github.com/aliyun/terraform-provider-alicloud/issues/7440))
- resource/alicloud_ecs_disk: Adds valid value PL0 for argument performance_level. ([#7442](https://github.com/aliyun/terraform-provider-alicloud/issues/7442))
- resource/alicloud_instance: Added the field network_interface_traffic_mode, network_card_index, queue_pair_number, network_interfaces.network_card_index, network_interfaces.queue_pair_number. ([#7445](https://github.com/aliyun/terraform-provider-alicloud/issues/7445))
- resource/alicloud_dcdn_domain: add new attribute cert_region, env, function_type, scene. ([#7451](https://github.com/aliyun/terraform-provider-alicloud/issues/7451))
- resource/alicloud_maxcompute_project: remove attribute order_type. ([#7453](https://github.com/aliyun/terraform-provider-alicloud/issues/7453))
- resource/alicloud_ddoscoo_instance: Removed the product_plan enums limitation. ([#7457](https://github.com/aliyun/terraform-provider-alicloud/issues/7457))
- resource/alicloud_vpc: add new attribute is_default, system_route_table_description, system_route_table_name. ([#7459](https://github.com/aliyun/terraform-provider-alicloud/issues/7459))
- resource/alicloud_instance: Added the field vpc_id; Fixed the update bug in field security_groups. ([#7461](https://github.com/aliyun/terraform-provider-alicloud/issues/7461))
- resource/alicloud_slb_server_group: Added the field tags. ([#7465](https://github.com/aliyun/terraform-provider-alicloud/issues/7465))
- resource/alicloud_polardb_cluster: upd proxy parameters. ([#7467](https://github.com/aliyun/terraform-provider-alicloud/issues/7467))
- resource/alicloud_vpc_public_ip_address_pool: add new attribute biz_type, security_protection_types. ([#7473](https://github.com/aliyun/terraform-provider-alicloud/issues/7473))
- resource/alicloud_ess_scaling_configuration: fix max_price is zero. ([#7450](https://github.com/aliyun/terraform-provider-alicloud/issues/7450))
- resource/alicloud_cs_kubernetes_node_pool: output error message when operating instances failed; fix diff instances logic for attach or remove. ([#7464](https://github.com/aliyun/terraform-provider-alicloud/issues/7464))
- data-source/alicloud_direct_mail_domains: Added the field domain_record, host_record, dns_dmarc, dkim_auth_status, dkim_rr, dkim_public_key, dmarc_auth_status, dmarc_record, dmarc_host_record. ([#7448](https://github.com/aliyun/terraform-provider-alicloud/issues/7448))
- docs: fix link in rdc_organization. ([#7458](https://github.com/aliyun/terraform-provider-alicloud/issues/7458))
- docs: Improved the document eci_container_group. ([#7462](https://github.com/aliyun/terraform-provider-alicloud/issues/7462))
- docs: improve description for maxcompute project. ([#7478](https://github.com/aliyun/terraform-provider-alicloud/issues/7478))

BUG FIXES:

- provider: Fixed nil pointer panic while computePeriodByUnit. ([#7474](https://github.com/aliyun/terraform-provider-alicloud/issues/7474))
- resource/alicloud_ess_scaling_group: Fixed weighted_capacity and spot_price_limit is null. ([#7418](https://github.com/aliyun/terraform-provider-alicloud/issues/7418))
- resource/alicloud_kvstore_instance: Fixed the panic error caused by auto_renew_period. ([#7446](https://github.com/aliyun/terraform-provider-alicloud/issues/7446))
- resource/alicloud_ess_eci_scaling_configuration: Fix cpu_options_core and cpu_options_threads_per_core is zero. ([#7469](https://github.com/aliyun/terraform-provider-alicloud/issues/7469))
- resource/alicloud_amqp_instance: fix bug while creating instance use a domestic account in ap-southeast-1. ([#7476](https://github.com/aliyun/terraform-provider-alicloud/issues/7476))
- data-source/alicloud_cen_transit_router_service: Fixes the error Forbbiden.TransitRouterServiceNotOpen. ([#7443](https://github.com/aliyun/terraform-provider-alicloud/issues/7443))

## 1.227.0 (July 10, 2024)

- **New Resource:** `alicloud_ens_nat_gateway` ([#7425](https://github.com/aliyun/terraform-provider-alicloud/issues/7425))
- **New Resource:** `alicloud_ens_eip_instance_attachment` ([#7425](https://github.com/aliyun/terraform-provider-alicloud/issues/7425))
- **New Resource:** `alicloud_gpdb_external_data_service` ([#7430](https://github.com/aliyun/terraform-provider-alicloud/issues/7430))
- **New Resource:** `alicloud_gpdb_remote_adb_data_source` ([#7430](https://github.com/aliyun/terraform-provider-alicloud/issues/7430))
- **New Resource:** `alicloud_gpdb_streaming_data_service` ([#7430](https://github.com/aliyun/terraform-provider-alicloud/issues/7430))
- **New Resource:** `alicloud_gpdb_streaming_data_source` ([#7430](https://github.com/aliyun/terraform-provider-alicloud/issues/7430))

ENHANCEMENTS:

- resource/alicloud_emrv2_cluster: supported create auto scaling policies when create emr cluster. ([#7262](https://github.com/aliyun/terraform-provider-alicloud/issues/7262))
- resource/alicloud_ess_scaling_group: add scaling_policy and max_instance_lifetime. ([#7393](https://github.com/aliyun/terraform-provider-alicloud/issues/7393))
- resource/alicloud_ess_eci_scaling_configuration: add cpu_options_threads_per_core and cpu_options_core. ([#7396](https://github.com/aliyun/terraform-provider-alicloud/issues/7396))
- resource/alicloud_dcdn_domain_config: Added retry strategy for error code FlowControlError. ([#7405](https://github.com/aliyun/terraform-provider-alicloud/issues/7405))
- resource/alicloud_ga_listener: Added the field idle_timeout, request_timeout. ([#7410](https://github.com/aliyun/terraform-provider-alicloud/issues/7410))
- resource/alicloud_cloud_storage_gateway_gateway_cache_disk: Added the field performance_level; Supported cache_disk_category set to cloud_essd. ([#7412](https://github.com/aliyun/terraform-provider-alicloud/issues/7412))
- resource/alicloud_oss_bucket: Improved the filed resource_group_id. ([#7414](https://github.com/aliyun/terraform-provider-alicloud/issues/7414))
- resource/alicloud_adb_resource_group: Added the field users; Improved alicloud_adb_resource_group testcase. ([#7417](https://github.com/aliyun/terraform-provider-alicloud/issues/7417))
- resource/alicloud_image: add new attribute boot_mode, detection_strategy, features etc. ([#7420](https://github.com/aliyun/terraform-provider-alicloud/issues/7420))
- resource/alicloud_ens_instance: remove Required label for internet_max_bandwidth_out; resource/alicloud_ens_vswitch: modify timeoutes threshold. ([#7422](https://github.com/aliyun/terraform-provider-alicloud/issues/7422))
- resource/alicloud_ga_bandwidth_package_attachment: Updated action DescribeAccelerator to DescribeBandwidthPackage to fix read error. ([#7423](https://github.com/aliyun/terraform-provider-alicloud/issues/7423))
- resource/alicloud_polardb_endpoint: return ssl_enabled;resource/alicloud_polardb_endpoint_test: support returning ssl_enabled;resource/alicloud_polardb_cluster_endpoint: return ssl_enabled;resource/alicloud_polardb_cluster_endpoint_test: support returning ssl_enabled;resource/alicloud_polardb_primary_endpoint: return ssl_enabled;resource/alicloud_polardb_primary_endpoint_test: support returning ssl_enabled. ([#7426](https://github.com/aliyun/terraform-provider-alicloud/issues/7426))
- resource/alicloud_redis_tair_instance: add new attribute security_group_id, ssl_enabled. ([#7429](https://github.com/aliyun/terraform-provider-alicloud/issues/7429))
- resource/alicloud_dfs_file_system: remove Required label for zone_id. ([#7436](https://github.com/aliyun/terraform-provider-alicloud/issues/7436))
- docs: fix typo in description of click_house_regions. ([#7413](https://github.com/aliyun/terraform-provider-alicloud/issues/7413))
- docs: update scaling_policy,max_instance_lifetime,cpu_options_core and cpu_options_core available version. ([#7415](https://github.com/aliyun/terraform-provider-alicloud/issues/7415))
- docs: update subcategory for alicloud_cen_instance_grant and alicloud_ddos_bgp_policy. ([#7416](https://github.com/aliyun/terraform-provider-alicloud/issues/7416))
- docs: improve description for tair instance. ([#7433](https://github.com/aliyun/terraform-provider-alicloud/issues/7433))
- docs: improve description for ecs image. ([#7434](https://github.com/aliyun/terraform-provider-alicloud/issues/7434))

## 1.226.0 (July 2, 2024)

- **New Resource:** `alicloud_alb_load_balancer_security_group_attachment` ([#7397](https://github.com/aliyun/terraform-provider-alicloud/issues/7397))
- **New Resource:** `alicloud_cen_transit_router_ecr_attachment` ([#7400](https://github.com/aliyun/terraform-provider-alicloud/issues/7400))
- **New Resource:** `alicloud_ddos_bgp_policy` ([#7402](https://github.com/aliyun/terraform-provider-alicloud/issues/7402))

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: create dbCluster reduce time consumption. ([#7328](https://github.com/aliyun/terraform-provider-alicloud/issues/7328))
- resource/alicloud_kvstore_instance: Added the field read_only_count, slave_read_only_count; Refactored resourceAliCloudKvstoreInstanceCreate. ([#7341](https://github.com/aliyun/terraform-provider-alicloud/issues/7341))
- resource/alicloud_ga_accelerator: Added the field resource_group_id. ([#7378](https://github.com/aliyun/terraform-provider-alicloud/issues/7378))
- resource/alicloud_ga_acl: Added the field resource_group_id. ([#7389](https://github.com/aliyun/terraform-provider-alicloud/issues/7389))
- resource/alicloud_ga_basic_accelerator: Added the field resource_group_id. ([#7391](https://github.com/aliyun/terraform-provider-alicloud/issues/7391))
- resource/alicloud_ga_bandwidth_package: Added the field resource_group_id. ([#7394](https://github.com/aliyun/terraform-provider-alicloud/issues/7394))
- resource/alicloud_cen_instance: add retry while deleting instance. ([#7401](https://github.com/aliyun/terraform-provider-alicloud/issues/7401))
- resource/alicloud_ecs_launch_template: add new attribute auto_renew, auto_renew_period and period_unit. ([#7404](https://github.com/aliyun/terraform-provider-alicloud/issues/7404))
- docs: Improved the document cloud_storage_gateway_gateway. ([#7399](https://github.com/aliyun/terraform-provider-alicloud/issues/7399))

BUG FIXES:

- resource/alicloud_polardb_cluster: fix create cluster issue;resouce/alicloud_polardb_cluster_test testcase: TestAccAliCloudPolarDBCluster_CreateDBCluster. ([#7390](https://github.com/aliyun/terraform-provider-alicloud/issues/7390))
- resource/alicloud_ons_topic: fix bug while creating topic. ([#7395](https://github.com/aliyun/terraform-provider-alicloud/issues/7395))
- resource/alicloud_log_store: fix bug while creating Metrics telemetry_type. ([#7409](https://github.com/aliyun/terraform-provider-alicloud/issues/7409))

## 1.225.1 (June 26, 2024)

ENHANCEMENTS:

- client: Improved oss client. ([#7380](https://github.com/aliyun/terraform-provider-alicloud/issues/7380))
- resource/alicloud_ess_alarm: add expressions and expressions_logic_operator. ([#7298](https://github.com/aliyun/terraform-provider-alicloud/issues/7298))
- resource/alicloud_ess_scaling_group: support composable and add az_balance,allocation_strategy and spot_allocation_strategy. ([#7329](https://github.com/aliyun/terraform-provider-alicloud/issues/7329))
- resource/alicloud_ess_scaling_group: fix alb_server_group conflict. ([#7333](https://github.com/aliyun/terraform-provider-alicloud/issues/7333))
- resource/alicloud_mongodb_sharding_instance: Added the field storage_type; Removed the ForceNew for field engine_version; Supported for new action UpgradeDBInstanceEngineVersion. ([#7334](https://github.com/aliyun/terraform-provider-alicloud/issues/7334))
- resource/alicloud_slb_rule: modify cookie_timeout validation. ([#7351](https://github.com/aliyun/terraform-provider-alicloud/issues/7351))
- resource/alicloud_kms_key: Added error code Forbidden.ResourceNotFound. ([#7352](https://github.com/aliyun/terraform-provider-alicloud/issues/7352))
- resource/alicloud_kms_secret: Added error code Forbidden.ResourceNotFound. ([#7353](https://github.com/aliyun/terraform-provider-alicloud/issues/7353))
- resource/alicloud_ddosbgp_ip: Added the field member_uid. ([#7354](https://github.com/aliyun/terraform-provider-alicloud/issues/7354))
- resource/alicloud_click_house_db_cluster: Added support for in-place cluster node group and class upgrade. ([#7360](https://github.com/aliyun/terraform-provider-alicloud/issues/7360))
- resource/alicloud_ecs_disk: supports new category. ([#7363](https://github.com/aliyun/terraform-provider-alicloud/issues/7363))
- resource/alicloud_common_bandwidth_package: improve code implementation and document. ([#7368](https://github.com/aliyun/terraform-provider-alicloud/issues/7368))
- resource/alicloud_common_bandwidth_package_attachment: improve code implementation and document. ([#7369](https://github.com/aliyun/terraform-provider-alicloud/issues/7369))
- resource/alicloud_eci_container_group: add privileged. ([#7372](https://github.com/aliyun/terraform-provider-alicloud/issues/7372))
- resource/alicloud_eip_address: improve document; resource/alicloud_eip_association: improve document; resource/alicloud_eip_segment_address: add new attribute zone, resource_group_id and segment_address_name. ([#7373](https://github.com/aliyun/terraform-provider-alicloud/issues/7373))
- docs: update auto_renew description for alicloud_cs_kubernetes_node_pool. ([#7359](https://github.com/aliyun/terraform-provider-alicloud/issues/7359))
- docs: improve description for eip address. ([#7374](https://github.com/aliyun/terraform-provider-alicloud/issues/7374))
- docs: deprecate the product cddc, resource log_oss_shipper. ([#7376](https://github.com/aliyun/terraform-provider-alicloud/issues/7376))
- docs: Improve the example ecs_instance. ([#7382](https://github.com/aliyun/terraform-provider-alicloud/issues/7382))
- docs: improve document for ddosbgp_ip. ([#7384](https://github.com/aliyun/terraform-provider-alicloud/issues/7384))

BUG FIXES:

- provider: Fixed resourcesharing endpoint invalid error. ([#7364](https://github.com/aliyun/terraform-provider-alicloud/issues/7364))
- resource/alicloud_cloud_firewall_instance: Fixed account_number invalid error. ([#7357](https://github.com/aliyun/terraform-provider-alicloud/issues/7357))
- resource/alicloud_eip_association: fix bug while create and delete eip association. ([#7392](https://github.com/aliyun/terraform-provider-alicloud/issues/7392))
- resource/alicloud_cs_kubernetes_addon: fix WaitForState if addon exists. ([#7385](https://github.com/aliyun/terraform-provider-alicloud/issues/7385))
- resource/alicloud_db_instance: Fixed dockeronecs instance tde query. ([#7343](https://github.com/aliyun/terraform-provider-alicloud/issues/7343))

## 1.225.0 (June 14, 2024)

- **New Resource:** `alicloud_express_connect_traffic_qos` ([#7282](https://github.com/aliyun/terraform-provider-alicloud/issues/7282))
- **New Resource:** `alicloud_express_connect_traffic_qos_rule` ([#7282](https://github.com/aliyun/terraform-provider-alicloud/issues/7282))
- **New Resource:** `alicloud_express_connect_traffic_qos_queue` ([#7282](https://github.com/aliyun/terraform-provider-alicloud/issues/7282))
- **New Resource:** `alicloud_express_connect_traffic_qos_association` ([#7282](https://github.com/aliyun/terraform-provider-alicloud/issues/7282))
- **New Resource:** `alicloud_express_connect_router_express_connect_router` ([#7330](https://github.com/aliyun/terraform-provider-alicloud/issues/7330))
- **New Resource:** `alicloud_express_connect_router_tr_association` ([#7330](https://github.com/aliyun/terraform-provider-alicloud/issues/7330))
- **New Resource:** `alicloud_express_connect_router_vbr_child_instance` ([#7330](https://github.com/aliyun/terraform-provider-alicloud/issues/7330))
- **New Resource:** `alicloud_express_connect_router_vpc_association` ([#7330](https://github.com/aliyun/terraform-provider-alicloud/issues/7330))
- **New Resource:** `alicloud_gpdb_db_resource_group` ([#7346](https://github.com/aliyun/terraform-provider-alicloud/issues/7346))
- **New Data Source:** `alicloud_cms_site_monitors` ([#7326](https://github.com/aliyun/terraform-provider-alicloud/issues/7326))

ENHANCEMENTS:

- resource/alicloud_service_mesh_service_mesh: supports attribute mesh_config modifiable. ([#7279](https://github.com/aliyun/terraform-provider-alicloud/issues/7279))
- resource/alicloud_vpc_bgp_peer: add new attribute bgp_peer_name. ([#7281](https://github.com/aliyun/terraform-provider-alicloud/issues/7281))
- resource/alicloud_vpc: add retry for DependencyViolation.SecurityGroup. ([#7295](https://github.com/aliyun/terraform-provider-alicloud/issues/7295))
- resource/alicloud_ecs_disk: adjust timeouts; resource/alicloud_ecs_disk_attachment: adjust timeouts. ([#7314](https://github.com/aliyun/terraform-provider-alicloud/issues/7314))
- resource/alicloud_ons_topic: add state wait while creating. ([#7315](https://github.com/aliyun/terraform-provider-alicloud/issues/7315))
- resource/alicloud_click_house_db_cluster: Added support for cluster auto renew. ([#7317](https://github.com/aliyun/terraform-provider-alicloud/issues/7317))
- resource/alicloud_ots_table: support new sse type ByOk and allow_update param; resource/alicloud_ots_search_index: fix optional bug of index_setting and index_sort. ([#7320](https://github.com/aliyun/terraform-provider-alicloud/issues/7320))
- resource/alicloud_image_import: Added the field boot_mode; Improved alicloud_image_import testcase. ([#7322](https://github.com/aliyun/terraform-provider-alicloud/issues/7322))
- resource/alicloud_mongodb_instance: Removed the ForceNew for field engine_version; Supported for new action UpgradeDBInstanceEngineVersion. ([#7325](https://github.com/aliyun/terraform-provider-alicloud/issues/7325))
- resource/alicloud_cms_alarm: Supported comparison_operator set to GreaterThanYesterday, LessThanYesterday, GreaterThanLastWeek, LessThanLastWeek, GreaterThanLastPeriod, LessThanLastPeriod. ([#7345](https://github.com/aliyun/terraform-provider-alicloud/issues/7345))
- resource/alicloud_gpdb_instance: add new attribute resource_management_mode. ([#7346](https://github.com/aliyun/terraform-provider-alicloud/issues/7346))
- data-source/alicloud_cen_transit_router_available_resources: Added the field support_multicast, available_zones. ([#7338](https://github.com/aliyun/terraform-provider-alicloud/issues/7338))
- docs: fix examples for ecd, realtime_compute, sas. ([#7249](https://github.com/aliyun/terraform-provider-alicloud/issues/7249))
- docs: Improve code sample for alicloud_cs_kubernetes_node_pool; update node_name_mode description. ([#7266](https://github.com/aliyun/terraform-provider-alicloud/issues/7266))
- docs: improve document for hbase_instance_types. ([#7342](https://github.com/aliyun/terraform-provider-alicloud/issues/7342))
- docs: improve document for vpc. ([#7344](https://github.com/aliyun/terraform-provider-alicloud/issues/7344))
- docs: improve document for express_connect_router and express_connect. ([#7349](https://github.com/aliyun/terraform-provider-alicloud/issues/7349))

BUG FIXES:

- resource/alicloud_kvstore_instance: fix bug for creating status polling. ([#7318](https://github.com/aliyun/terraform-provider-alicloud/issues/7318))
- resource/alicloud_mongodb_instance: fix nil pointer err while read backup_period. ([#7327](https://github.com/aliyun/terraform-provider-alicloud/issues/7327))
- resource/alicloud_ots_instance: fix network_type_acl default values. ([#7337](https://github.com/aliyun/terraform-provider-alicloud/issues/7337))

## 1.224.0 (May 30, 2024)

- **New Resource:** `alicloud_api_gateway_access_control_list` ([#7278](https://github.com/aliyun/terraform-provider-alicloud/issues/7278))
- **New Resource:** `alicloud_nas_access_point` ([#7280](https://github.com/aliyun/terraform-provider-alicloud/issues/7280))
- **New Resource:** `alicloud_oss_bucket_access_monitor` ([#7289](https://github.com/aliyun/terraform-provider-alicloud/issues/7289))
- **New Resource:** `alicloud_oss_bucket_meta_query` ([#7289](https://github.com/aliyun/terraform-provider-alicloud/issues/7289))
- **New Resource:** `alicloud_oss_bucket_transfer_acceleration` ([#7289](https://github.com/aliyun/terraform-provider-alicloud/issues/7289))
- **New Resource:** `alicloud_oss_bucket_user_defined_log_fields` ([#7289](https://github.com/aliyun/terraform-provider-alicloud/issues/7289))
- **New Resource:** `alicloud_sls_scheduled_sql` ([#7290](https://github.com/aliyun/terraform-provider-alicloud/issues/7290))
- **New Resource:** `alicloud_oss_bucket_public_access_block` ([#7294](https://github.com/aliyun/terraform-provider-alicloud/issues/7294))
- **New Resource:** `alicloud_oss_account_public_access_block` ([#7294](https://github.com/aliyun/terraform-provider-alicloud/issues/7294))
- **New Resource:** `alicloud_oss_bucket_data_redundancy_transition` ([#7294](https://github.com/aliyun/terraform-provider-alicloud/issues/7294))
- **New Resource:** `alicloud_cloud_firewall_nat_firewall_control_policy` ([#7299](https://github.com/aliyun/terraform-provider-alicloud/issues/7299))
- **New Resource:** `alicloud_cloud_firewall_nat_firewall` ([#7302](https://github.com/aliyun/terraform-provider-alicloud/issues/7302))

ENHANCEMENTS:

- client: Improved bssopenapi client. ([#7274](https://github.com/aliyun/terraform-provider-alicloud/issues/7274))
- provider: add common function. ([#7270](https://github.com/aliyun/terraform-provider-alicloud/issues/7270))
- resource/alicloud_alikafka_instance: Added the field resource_group_id. ([#7247](https://github.com/aliyun/terraform-provider-alicloud/issues/7247))
- resource/alicloud_kms_key: Added the field policy; Improved alicloud_kms_key testcase. ([#7251](https://github.com/aliyun/terraform-provider-alicloud/issues/7251))
- resource/alicloud_ess_suspend_process: add fault tolerance. ([#7263](https://github.com/aliyun/terraform-provider-alicloud/issues/7263))
- resource/alicloud_kms_secret: Added the field policy, create_time; Improved alicloud_kms_secret testcase. ([#7264](https://github.com/aliyun/terraform-provider-alicloud/issues/7264))
- resource/alicloud_ess_scaling_group: add alb_server_group & resource_group_id and disable group retry fault tolerance. ([#7273](https://github.com/aliyun/terraform-provider-alicloud/issues/7273))
- resource/alicloud_redis_tair_instance: add new attribute cluster_backup_id, node_type, read_only_count, slave_read_only_count. ([#7276](https://github.com/aliyun/terraform-provider-alicloud/issues/7276))
- resource/alicloud_api_gateway_plugin: add new attribute create_time. ([#7278](https://github.com/aliyun/terraform-provider-alicloud/issues/7278))
- resource/alicloud_ssl_vpn_client_cert: update error code for DescribeSslVpnClientCert. ([#7286](https://github.com/aliyun/terraform-provider-alicloud/issues/7286))
- resource/alicloud_ons_group: improve processing logic for OnsGroupList. ([#7288](https://github.com/aliyun/terraform-provider-alicloud/issues/7288))
- resource/alicloud_eip_association: adjust the timeout period of the deletion operation. ([#7304](https://github.com/aliyun/terraform-provider-alicloud/issues/7304))
- data-source/alicloud_cen_transit_router_vpc_attachments: Added the field name_regex, vpc_id, transit_router_attachment_id, auto_publish_route_enabled. ([#7272](https://github.com/aliyun/terraform-provider-alicloud/issues/7272))
- docs: improve examples. ([#7286](https://github.com/aliyun/terraform-provider-alicloud/issues/7286))
- docs: Improved the document security_group_rule. ([#7296](https://github.com/aliyun/terraform-provider-alicloud/issues/7296))
- docs: Improved the document kms_key description. ([#7303](https://github.com/aliyun/terraform-provider-alicloud/issues/7303))
- docs: improve description for cloud_firewall_nat_firewall and cloud_firewall_nat_firewall_control_policy. ([#7307](https://github.com/aliyun/terraform-provider-alicloud/issues/7307))
- docs: improve document for sls_scheduled_sql. ([#7308](https://github.com/aliyun/terraform-provider-alicloud/issues/7308))
- docs: improve document for sls and oss. ([#7309](https://github.com/aliyun/terraform-provider-alicloud/issues/7309))
- testcase: add testcase for multiple ons group. ([#7288](https://github.com/aliyun/terraform-provider-alicloud/issues/7288))

BUG FIXES:

- resource/alicloud_polardb_cluster: bug fixed the serverless_steady_switch order. ([#7157](https://github.com/aliyun/terraform-provider-alicloud/issues/7157))
- data-source/alicloud_api_gateway_apis: Fixed the read bug; Added the field api_id. ([#7291](https://github.com/aliyun/terraform-provider-alicloud/issues/7291))

## 1.223.2 (May 22, 2024)

ENHANCEMENTS:

- resource/alicloud_simple_application_server_snapshot: update query status for create. ([#7240](https://github.com/aliyun/terraform-provider-alicloud/issues/7240))
- resource/alicloud_cs_managed_kubernetes: add param delete_options for delete operation; resource/alicloud_cs_kubernetes: add param delete_options for delete operation. ([#7241](https://github.com/aliyun/terraform-provider-alicloud/issues/7241))
- resource/alicloud_ecd_policy_group: add retry for 'InvalidPolicyStatus.Modification'. ([#7242](https://github.com/aliyun/terraform-provider-alicloud/issues/7242))
- resource/alicloud_kms_instance: support payment_type. ([#7244](https://github.com/aliyun/terraform-provider-alicloud/issues/7244))
- resource/alicloud_privatelink_vpc_endpoint: add new attribute policy_document. ([#7245](https://github.com/aliyun/terraform-provider-alicloud/issues/7245))
- resource/alicloud_cs_managed_kubernetes: output error message when failed to upgrade cluster;resource/alicloud_cs_kubernetes: output error message when failed to upgrade cluster;resource/alicloud_cs_edge_kubernetes: output error message when failed to upgrade cluster;resource/alicloud_cs_serverless_kubernetes: output error message when failed to upgrade cluster. ([#7248](https://github.com/aliyun/terraform-provider-alicloud/issues/7248))
- resource/alicloud_vpc: add retry for DependencyViolation.VSwitch; data-source/alicloud_route_tables: add retry for throttling. ([#7252](https://github.com/aliyun/terraform-provider-alicloud/issues/7252))
- resource/alicloud_ess_scaling_group: support load_balance health check. ([#7253](https://github.com/aliyun/terraform-provider-alicloud/issues/7253))
- resource/alicloud_instance: Added the field network_interfaces.vswitch_id, network_interfaces.network_interface_traffic_mode, network_interfaces.security_group_ids, enable_jumbo_frame. ([#7255](https://github.com/aliyun/terraform-provider-alicloud/issues/7255))
- resource/alicloud_eip_address: add new attributes mode, allocation_id. ([#7256](https://github.com/aliyun/terraform-provider-alicloud/issues/7256))
- resource/alicloud_ga_endpoint_group: Improved default update timeout; resource/alicloud_ga_ip_set: Improved default update timeout. ([#7259](https://github.com/aliyun/terraform-provider-alicloud/issues/7259))
- resource/alicloud_ecs_deployment_set: support more enumeration values for strategy. ([#7260](https://github.com/aliyun/terraform-provider-alicloud/issues/7260))
- resource/alicloud_security_group: tag resource while create phase. ([#7261](https://github.com/aliyun/terraform-provider-alicloud/issues/7261))
- resource/alicloud_nas_auto_snapshot_policy: add new attribute file_system_type. ([#7267](https://github.com/aliyun/terraform-provider-alicloud/issues/7267))
- resource/alicloud_message_service_queue: Optimization check function. ([#7271](https://github.com/aliyun/terraform-provider-alicloud/issues/7271))
- docs: fix datadisk category range,support cloud_essd. ([#7254](https://github.com/aliyun/terraform-provider-alicloud/issues/7254))
- docs: import example for nas. ([#7265](https://github.com/aliyun/terraform-provider-alicloud/issues/7265))
- docs: import description for kms_instance. ([#7269](https://github.com/aliyun/terraform-provider-alicloud/issues/7269))

BUG FIXES:

- resource/alicloud_alb_rule: fix validation of redirect_config.host. ([#7250](https://github.com/aliyun/terraform-provider-alicloud/issues/7250))

## 1.223.1 (May 13, 2024)

ENHANCEMENTS:

- resource/alicloud_cs_kubernetes_permissions: add throttling retry. ([#7183](https://github.com/aliyun/terraform-provider-alicloud/issues/7183))
- resource/alicloud_tsdb_instance: deprecate the resource. ([#7194](https://github.com/aliyun/terraform-provider-alicloud/issues/7194))
- resource/alicloud_oss_bucket_https_config: add resource not found code for describe. ([#7207](https://github.com/aliyun/terraform-provider-alicloud/issues/7207))
- resource/alicloud_polardb_cluster: modify paramater loose_polar_log_bin timeout fix. ([#7211](https://github.com/aliyun/terraform-provider-alicloud/issues/7211))
- resource/alicloud_service_mesh_service_mesh: add new attribute mesh_config.access_log.gateway_lifecycle etc. ([#7212](https://github.com/aliyun/terraform-provider-alicloud/issues/7212))
- resource/alicloud_ecs_network_interface_attachment: Added the field network_card_index; Improved alicloud_ecs_network_interface_attachment testcase. ([#7213](https://github.com/aliyun/terraform-provider-alicloud/issues/7213))
- resource/alicloud_cs_managed_kubernetes: update description of slb_id, cluster_spec, encryption_provider_key; remove limit of pod_vswitch_ids and update pod_vswitch_ids description. resource/alicloud_cs_kubernetes: update slb_id description; remove limit of pod_vswitch_ids and update pod_vswitch_ids description. ([#7215](https://github.com/aliyun/terraform-provider-alicloud/issues/7215))
- resource/alicloud_click_house_account: Added support for creating super account. ([#7216](https://github.com/aliyun/terraform-provider-alicloud/issues/7216))
- resource/alicloud_click_house_db_cluster: Added support for cluster version 23.8, added support for in-place cluster storage upgrade. ([#7221](https://github.com/aliyun/terraform-provider-alicloud/issues/7221))
- resource/alicloud_db_instance: add geberal_essd specification;data-source/alicloud_db_zones: add geberal_essd cloud_auto specification;resource/alicloud_rds_account: add IncorrectDBInstanceState error code. ([#7222](https://github.com/aliyun/terraform-provider-alicloud/issues/7222))
- resource/alicloud_ess_alb_server_group_attachment: add destory retry and fault tolerance. ([#7223](https://github.com/aliyun/terraform-provider-alicloud/issues/7223))
- resource/alicloud_cs_kubernetes_node_pool: support param update_nodes, security_hardening_os; deperacted cis_enabled. ([#7224](https://github.com/aliyun/terraform-provider-alicloud/issues/7224))
- resource/alicloud_ess_scaling_group: add destroy retry and fault tolerance. ([#7227](https://github.com/aliyun/terraform-provider-alicloud/issues/7227))
- resource/alicloud_cen_transit_router_peer_attachment: add new attribute default_link_type. ([#7228](https://github.com/aliyun/terraform-provider-alicloud/issues/7228))
- resource/alicloud_ecs_network_interface: Added retry strategy for error code InvalidOperation.InvalidEniType. ([#7236](https://github.com/aliyun/terraform-provider-alicloud/issues/7236))
- data-source/alicloud_instance_types: Support filter minimum_eni_private_ip_address_quantity. ([#7217](https://github.com/aliyun/terraform-provider-alicloud/issues/7217))
- docs: fix examples for adb, cms, ack, dfs, dms, hbr. ([#7178](https://github.com/aliyun/terraform-provider-alicloud/issues/7178))
- docs: Improved the document ga_endpoint_group description. ([#7218](https://github.com/aliyun/terraform-provider-alicloud/issues/7218))
- docs: Improved the document redis_tair_instance description. ([#7219](https://github.com/aliyun/terraform-provider-alicloud/issues/7219))
- docs: modify resource_alicloud cs_kubernetes_permissions doc for permissions param. ([#7230](https://github.com/aliyun/terraform-provider-alicloud/issues/7230))

BUG FIXES:

- resource/alicloud_db_instance: fix kms authorization problem. ([#7162](https://github.com/aliyun/terraform-provider-alicloud/issues/7162))
- resource/alicloud_ga_forwarding_rule: Fixed the update bug in field forwarding_rule_name. ([#7210](https://github.com/aliyun/terraform-provider-alicloud/issues/7210))
- resource/alicloud_emrv2_cluster: Fixed bootstrap_scripts out of order. ([#7229](https://github.com/aliyun/terraform-provider-alicloud/issues/7229))
- resource/alicloud_hbr_policy: fix bug while set rules.backup_type empty. ([#7231](https://github.com/aliyun/terraform-provider-alicloud/issues/7231))
- resource/alicloud_cen_transit_router_peer_attachment: add resource not found code. ([#7237](https://github.com/aliyun/terraform-provider-alicloud/issues/7237))

## 1.223.0 (April 29, 2024)

- **New Resource:** `alicloud_oss_bucket_cors` ([#7188](https://github.com/aliyun/terraform-provider-alicloud/issues/7188))
- **New Resource:** `alicloud_sls_alert` ([#7193](https://github.com/aliyun/terraform-provider-alicloud/issues/7193))

ENHANCEMENTS:

- resource/alicloud_mongodb_sharding_instance: Added the field config_server_list. ([#7136](https://github.com/aliyun/terraform-provider-alicloud/issues/7136))
- resource/alicloud_ess_eci_scaling_configuration: add instance_types. ([#7171](https://github.com/aliyun/terraform-provider-alicloud/issues/7171))
- resource/alicloud_polardb_cluster_endpoint: Change parameter modification sequence("connection_prefix", "ssl_enabled"). resource/alicloud_polardb_endpoint: Change parameter modification sequence("connection_prefix", "ssl_enabled"). ([#7179](https://github.com/aliyun/terraform-provider-alicloud/issues/7179))
- resource/alicloud_ecs_network_interface: Added the field instance_type, network_interface_traffic_mode. ([#7181](https://github.com/aliyun/terraform-provider-alicloud/issues/7181))
- resource/alicloud_ga_endpoint_group: Supported health_check_protocol set to TCP, HTTP, HTTPS. ([#7187](https://github.com/aliyun/terraform-provider-alicloud/issues/7187))
- resource/alicloud_vpc_ipv6_egress_rule: add retry code for create. ([#7189](https://github.com/aliyun/terraform-provider-alicloud/issues/7189))
- resource/alicloud_security_group: prolong delete timeout. ([#7190](https://github.com/aliyun/terraform-provider-alicloud/issues/7190))
- resource/alicloud_ecs_disk: Add idempotent parameters for Update operation. ([#7198](https://github.com/aliyun/terraform-provider-alicloud/issues/7198))
- resource/alicloud_log_store: optimize Metrics telemetry type code implementation while create and update; resource/alicloud_log_project: Add constraint for project_name. ([#7201](https://github.com/aliyun/terraform-provider-alicloud/issues/7201))
- resource/alicloud_vpn_route_entry: add retry code for delete operation; resource/alicloud_vpn_connection: Optimized code implementation. ([#7204](https://github.com/aliyun/terraform-provider-alicloud/issues/7204))
- resource/alicloud_vpn_route_entry: add resource not found code for describe operation. ([#7206](https://github.com/aliyun/terraform-provider-alicloud/issues/7206))
- docs: import example for oss. ([#7191](https://github.com/aliyun/terraform-provider-alicloud/issues/7191))
- docs: modify subcategory for sls alert. ([#7202](https://github.com/aliyun/terraform-provider-alicloud/issues/7202))

BUG FIXES:

- resource/alicloud_sae_application: Fixed the update bug in field command_args, custom_host_alias, oss_mount_descs, config_map_mount_desc, liveness, readiness, post_start, pre_stop, tomcat_config, update_strategy. ([#7168](https://github.com/aliyun/terraform-provider-alicloud/issues/7168))

## 1.222.0 (April 23, 2024)

- **New Resource:** `alicloud_oss_bucket_versioning` ([#7174](https://github.com/aliyun/terraform-provider-alicloud/issues/7174))
- **New Resource:** `alicloud_oss_bucket_request_payment` ([#7174](https://github.com/aliyun/terraform-provider-alicloud/issues/7174))
- **New Resource:** `alicloud_oss_bucket_server_side_encryption` ([#7174](https://github.com/aliyun/terraform-provider-alicloud/issues/7174))
- **New Resource:** `alicloud_oss_bucket_logging` ([#7174](https://github.com/aliyun/terraform-provider-alicloud/issues/7174))

ENHANCEMENTS:

- provider: improves the assume role with oidc by removing checking access key. ([#7172](https://github.com/aliyun/terraform-provider-alicloud/issues/7172))
- provider: improves the assume role requests by setting protocol to HTTPS. ([#7180](https://github.com/aliyun/terraform-provider-alicloud/issues/7180))
- resource/alicloud_db_instance: add new attribute db_param_group_id. ([#7091](https://github.com/aliyun/terraform-provider-alicloud/issues/7091))
- resource/alicloud_cs_kubernetes_permissions: modify sdk. ([#7100](https://github.com/aliyun/terraform-provider-alicloud/issues/7100))
- resource/alicloud_cs_*: add retry for general error scenario; data-source/alicloud_cs_*: add retry for general error scenario and fix testcases. ([#7123](https://github.com/aliyun/terraform-provider-alicloud/issues/7123))
- resource/alicloud_ecs_disk_attachment: add retry for DisksDetachingOnEcsExceeded in DetachDisk. ([#7152](https://github.com/aliyun/terraform-provider-alicloud/issues/7152))
- resource/alicloud_api_gateway_group: update description as optional. ([#7158](https://github.com/aliyun/terraform-provider-alicloud/issues/7158))
- resource/alicloud_sddp_rule: Improved alicloud_sddp_rule testcase. ([#7159](https://github.com/aliyun/terraform-provider-alicloud/issues/7159))
- resource/alicloud_alb_server_group: check StickySessionConfig before set. ([#7163](https://github.com/aliyun/terraform-provider-alicloud/issues/7163))
- resource/alicloud_ess_scaling_rule: support PredictiveScalingRule and add attributes of predictive_scaling_mode, initial_max_size, predictive_value_behavior, predictive_value_buffer, predictive_task_buffer_time. ([#7164](https://github.com/aliyun/terraform-provider-alicloud/issues/7164))
- resource/alicloud_cloud_firewall_instance: update ip_number, cfw_log, band_width, spec as Optional. ([#7166](https://github.com/aliyun/terraform-provider-alicloud/issues/7166))
- resource/alicloud_ecs_disk: Add idempotent parameters and retry code for CreateDisk. ([#7173](https://github.com/aliyun/terraform-provider-alicloud/issues/7173))
- data-source/alicloud_instance_types: Support filter instance_type. ([#7160](https://github.com/aliyun/terraform-provider-alicloud/issues/7160))
- docs: optimize description for alicloud_oss_bucket_referer. ([#7161](https://github.com/aliyun/terraform-provider-alicloud/issues/7161))
- docs: optimize description for alicloud_alikafka_instance. ([#7175](https://github.com/aliyun/terraform-provider-alicloud/issues/7175))
- docs: resource/alicloud_brain_industrial_pid_organization: deprecated from version 1.222.0; resource/alicloud_brain_industrial_pid_project: deprecated from version 1.222.0. ([#7177](https://github.com/aliyun/terraform-provider-alicloud/issues/7177))

BUG FIXES:

- resource/alicloud_resource_manager_resource_directory: fix the paging queries of ListTagResources. ([#7151](https://github.com/aliyun/terraform-provider-alicloud/issues/7151))
- resource/alicloud_amqp_instance: Fixed the product code for endpoint. ([#7167](https://github.com/aliyun/terraform-provider-alicloud/issues/7167))

## 1.221.0 (April 15, 2024)

- **New Resource:** `alicloud_hbr_policy` ([#7142](https://github.com/aliyun/terraform-provider-alicloud/issues/7142))
- **New Resource:** `alicloud_hbr_policy_binding` ([#7142](https://github.com/aliyun/terraform-provider-alicloud/issues/7142))

ENHANCEMENTS:

- service: skip UNBINDING entries while deleting vpc networl acl. ([#7147](https://github.com/aliyun/terraform-provider-alicloud/issues/7147))
- resource/alicloud_kvstore_instance: add asynchronous query for function delete. ([#7110](https://github.com/aliyun/terraform-provider-alicloud/issues/7110))
- resource/alicloud_dcdn_domain_config: Added the field parent_id. ([#7124](https://github.com/aliyun/terraform-provider-alicloud/issues/7124))
- resource/alicloud_ots_instance: not allowed to be accessed from the public network by default; data-source/alicloud_ots_instances: network property update. ([#7135](https://github.com/aliyun/terraform-provider-alicloud/issues/7135))
- resource/alicloud_instance: remove the MaxItems of network_interfaces. ([#7138](https://github.com/aliyun/terraform-provider-alicloud/issues/7138))
- resource/alicloud_ess_scaling_rule: Add attributes of scale_out_evaluation_count,scale_in_evaluation_count and min_adjustment_magnitude. ([#7139](https://github.com/aliyun/terraform-provider-alicloud/issues/7139))
- resource/alicloud_ess_attachment: add filter for query. ([#7140](https://github.com/aliyun/terraform-provider-alicloud/issues/7140))
- resource/alicloud_nlb_server_group: add new supprot type for scheduler. ([#7146](https://github.com/aliyun/terraform-provider-alicloud/issues/7146))
- resource/alicloud_vpc_dhcp_options_set: support tag resource while create. ([#7148](https://github.com/aliyun/terraform-provider-alicloud/issues/7148))
- resource/alicloud_vpc: support attribute enable_ipv6 modify. ([#7150](https://github.com/aliyun/terraform-provider-alicloud/issues/7150))
- resource/alicloud_network_acl: Optimized cleanup before delete NetworkAcl. ([#7156](https://github.com/aliyun/terraform-provider-alicloud/pull/7156))
- data-source/alicloud_express_connect_physical_connection_service: add errcode for service opened. ([#7129](https://github.com/aliyun/terraform-provider-alicloud/issues/7129))
- docs: nonsupport region ap-south-1. ([#7134](https://github.com/aliyun/terraform-provider-alicloud/issues/7134))
- docs: optimize for non-compatible changes for kvstore_instance. ([#7145](https://github.com/aliyun/terraform-provider-alicloud/issues/7145))
- testcase: skip testcase for cms open service ([#7149](https://github.com/aliyun/terraform-provider-alicloud/issues/7149))

## 1.220.1 (April 3, 2024)

ENHANCEMENTS:

- docs: Not support for ap-southeast-2 and ap-south-1 region. ([#7127](https://github.com/aliyun/terraform-provider-alicloud/pull/7127))

BUG FIXES:

- data-source/alicloud_log_service: Upgrade sdk. ([#7126](https://github.com/aliyun/terraform-provider-alicloud/pull/7126))

## 1.220.0 (April 1, 2024)

- **New Resource:** `alicloud_oss_bucket_acl` ([#7052](https://github.com/aliyun/terraform-provider-alicloud/issues/7052))
- **New Resource:** `alicloud_oss_bucket_referer` ([#7102](https://github.com/aliyun/terraform-provider-alicloud/issues/7102))
- **New Resource:** `alicloud_oss_bucket_https_config` ([#7102](https://github.com/aliyun/terraform-provider-alicloud/issues/7102))
- **New Resource:** `alicloud_oss_bucket_policy` ([#7102](https://github.com/aliyun/terraform-provider-alicloud/issues/7102))
- **New Data Source:** `alicloud_cloud_monitor_service_hybrid_double_writes` ([#7096](https://github.com/aliyun/terraform-provider-alicloud/issues/7096))

ENHANCEMENTS:

- provider: supports assuming role with oidc. ([#7079](https://github.com/aliyun/terraform-provider-alicloud/issues/7079))
- provider: Upgrades cs sdk to v5.0.0. ([#7088](https://github.com/aliyun/terraform-provider-alicloud/issues/7088))
- resource/alicloud_cs_kubernetes_permissions: fix deleted and update bug; resource/alicloud_cs_kubernetes_addon: support cleanup_cloud_resources param for deleting addon ack-virtual-node; fix deleting for undeletable addons; compat for customized config; fix wrong status(success) after failing to create or update. ([#6996](https://github.com/aliyun/terraform-provider-alicloud/issues/6996))
- resource/alicloud_ess_attachment: add attribute of entrusted lifecycle_hook and load_balancer_weights. ([#7058](https://github.com/aliyun/terraform-provider-alicloud/issues/7058))
- resource/alicloud_resource_manager_resource_group: Added the field tags. ([#7067](https://github.com/aliyun/terraform-provider-alicloud/issues/7067))
- resource/alicloud_oss_bucket: check NotImplemented error for resource group. ([#7074](https://github.com/aliyun/terraform-provider-alicloud/issues/7074))
- resource/alicloud_mse_cluster: add new attribute payment_type, tags. ([#7076](https://github.com/aliyun/terraform-provider-alicloud/issues/7076))
- resource/alicloud_cen_transit_router_multicast_domain: Added retry strategy for error code Operation.Blocking. ([#7080](https://github.com/aliyun/terraform-provider-alicloud/issues/7080))
- resource/alicloud_maxcompute_project: update attributes properties, security_properties as TypeList. ([#7082](https://github.com/aliyun/terraform-provider-alicloud/issues/7082))
- resource/alicloud_cdn_domain_config: Added the field parent_id. ([#7089](https://github.com/aliyun/terraform-provider-alicloud/issues/7089))
- resource/alicloud_nlb_server_group_server_attachment: add retry code for create and delete operation. ([#7090](https://github.com/aliyun/terraform-provider-alicloud/issues/7090))
- resource/alicloud_network_acl: add new attributes egress_acl_entries.entry_type, egress_acl_entries.ip_version. ([#7092](https://github.com/aliyun/terraform-provider-alicloud/issues/7092))
- resource/alicloud_dcdn_ipa_domain: update default timeout for create and update, add retry strategy for ServiceBusy. ([#7097](https://github.com/aliyun/terraform-provider-alicloud/issues/7097))
- resource/alicloud_oss_bucket: mark acl as Computed, Deprecated. ([#7099](https://github.com/aliyun/terraform-provider-alicloud/issues/7099))
- resource/alicloud_ess_scaling_configuration: add burstable_performance excluded_instance_types and architectures attributes of instance_pattern_info. ([#7101](https://github.com/aliyun/terraform-provider-alicloud/issues/7101))
- resource/alicloud_ga_listener: Added the field http_version. ([#7103](https://github.com/aliyun/terraform-provider-alicloud/issues/7103))
- resource/alicloud_ga_ip_set: Supported ip_version set to DUAL_STACK. ([#7109](https://github.com/aliyun/terraform-provider-alicloud/issues/7109))
- resource/alicloud_cloud_firewall_instance: Supported payment_type set to PayAsYouGo; Supported for new action ReleasePostInstance. ([#7111](https://github.com/aliyun/terraform-provider-alicloud/issues/7111))
- docs: mark referer_config, policy as Deprecated for alicloud_oss_bucket. ([#7112](https://github.com/aliyun/terraform-provider-alicloud/issues/7112))
- docs: Improved the document alicloud_slb_rule. ([#7081](https://github.com/aliyun/terraform-provider-alicloud/issues/7081))
- docs: Improved the document slb_listener. ([#7083](https://github.com/aliyun/terraform-provider-alicloud/issues/7083))
- docs: Improved the document service_mesh_service_meshes. ([#7084](https://github.com/aliyun/terraform-provider-alicloud/issues/7084))
- docs: deprecate the product cassandra. ([#7085](https://github.com/aliyun/terraform-provider-alicloud/issues/7085))
- docs: improve docs for cms_service, click_house_db_cluster, ecs_instance, rds_ddr_instance. ([#7098](https://github.com/aliyun/terraform-provider-alicloud/issues/7098))

BUG FIXES:

- resource/alicloud_cs_kubernetes_node_pool: fix export Attribute scaling_group_id. ([#7068](https://github.com/aliyun/terraform-provider-alicloud/issues/7068))
- resource/alicloud_db_instance: fix kms encryption issuess. ([#7069](https://github.com/aliyun/terraform-provider-alicloud/issues/7069))
- data-source/alicloud_quotas_template_applications: fix description of quota_category. ([#7087](https://github.com/aliyun/terraform-provider-alicloud/issues/7087))

## 1.219.0 (March 18, 2024)

- **New Resource:** `alicloud_log_alert_resource` ([#7032](https://github.com/aliyun/terraform-provider-alicloud/issues/7032))
- **New Resource:** `alicloud_api_gateway_plugin_attachment` ([#7034](https://github.com/aliyun/terraform-provider-alicloud/issues/7034))

ENHANCEMENTS:

- client: update brain_industrial endpoint. ([#7019](https://github.com/aliyun/terraform-provider-alicloud/issues/7019))
- resource/alicloud_event_bridge_rule: Update action UpdateTargets to PutTargets to fix update error. ([#7009](https://github.com/aliyun/terraform-provider-alicloud/issues/7009))
- resource/alicloud_adb_db_cluster: Added the field disk_encryption, kms_id; Added retry strategy for error code OperationDenied.OrderProcessing. ([#7012](https://github.com/aliyun/terraform-provider-alicloud/issues/7012))
- resource/alicloud_db_instance: adjust instance creation port. ([#7027](https://github.com/aliyun/terraform-provider-alicloud/issues/7027))
- resource/alicloud_api_gateway_api: add element to fc_service_config. ([#7034](https://github.com/aliyun/terraform-provider-alicloud/issues/7034))
- resource/alicloud_quotas_quota_alarm: Support for international languages. ([#7035](https://github.com/aliyun/terraform-provider-alicloud/issues/7035))
- resource/alicloud_polardb_cluster: modify the upgrade_type wait cluster maxscale proxy status. ([#7036](https://github.com/aliyun/terraform-provider-alicloud/issues/7036))
- resource/alicloud_polardb_cluster_endpoint: Remove ModifyEndpointAddress stateconf. resource/alicloud_polardb_endpoint: Remove ModifyEndpointAddress stateconf. resource/alicloud_polardb_endpoint_address: Remove ModifyEndPointAddress stateconf.. resource/alicloud_polardb_primary_endpoint: Remove ModifyEndPointAddress stateconf. ([#7038](https://github.com/aliyun/terraform-provider-alicloud/issues/7038))
- resource/alicloud_cs_kubernetes_node_pool: add new attributes compensate_with_on_demand, data_disks.bursting_enabled, data_disks.provisioned_iops, kubelet_configuration.allowed_unsafe_sysctls, kubelet_configuration.container_log_max_files etc. ([#7039](https://github.com/aliyun/terraform-provider-alicloud/issues/7039))
- resource/alicloud_oss_bucket: add new attribute resource_group_id. ([#7040](https://github.com/aliyun/terraform-provider-alicloud/issues/7040))
- resource/alicloud_arms_environment: add new attribute drop_metrics, managed_type. ([#7042](https://github.com/aliyun/terraform-provider-alicloud/issues/7042))
- resource/alicloud_resource_manager_account: update status 'deleting' as target. ([#7043](https://github.com/aliyun/terraform-provider-alicloud/issues/7043))
- resource/alicloud_oos_patch_baseline: add new attribute: approved_patches, approved_patches_enable_non_security, resource_group_id, sources, tags. ([#7044](https://github.com/aliyun/terraform-provider-alicloud/issues/7044))
- resource/alicloud_alikafka_instance_allowed_ip_attachment: Supported port_range set to 9094/9094, 9095/9095. ([#7046](https://github.com/aliyun/terraform-provider-alicloud/issues/7046))
- resource/alicloud_emrv2_cluster: optimized emrv2 cluster node group type. ([#7048](https://github.com/aliyun/terraform-provider-alicloud/issues/7048))
- resource/alicloud_logtail_config: Add last_modify_time parameter to resourceAlicloudLogtailConfig for conditional state refresh. ([#7049](https://github.com/aliyun/terraform-provider-alicloud/issues/7049))
- resource/alicloud_scdn_domain: deprecated from version 1.219.0; resource/alicloud_scdn_domain_config: deprecated from version 1.219.0; data-source/alicloud_cms_service:deprecated from version 1.219.0. ([#7050](https://github.com/aliyun/terraform-provider-alicloud/issues/7050))
- resource/alicloud_amqp_instance: add new attribute auto_renew, create_time, max_connections, period_cycle, serverless_charge_type. ([#7054](https://github.com/aliyun/terraform-provider-alicloud/issues/7054))
- resource/alicloud_vpc_public_ip_address_pool_cidr_block: add new attribute cidr_mask. ([#7056](https://github.com/aliyun/terraform-provider-alicloud/issues/7056))
- resource/alicloud_logtail_config: Fall back to server config on UpdateConfig failure and avoid using server config after GetConfig errors. ([#7057](https://github.com/aliyun/terraform-provider-alicloud/issues/7057))
- resource/alicloud_ecs_launch_template: remove default value for system_disk.performance_level. ([#7059](https://github.com/aliyun/terraform-provider-alicloud/issues/7059))
- resource/alicloud_quotas_*: Support for international languages; data-source/alicloud_quotas_*: Support for international languages. ([#7060](https://github.com/aliyun/terraform-provider-alicloud/issues/7060))
- resource/alicloud_vpc_network_acl_attachment: add retry code for delete. ([#7061](https://github.com/aliyun/terraform-provider-alicloud/issues/7061))
- resource/alicloud_instance: remove default value for system_disk_category. ([#7062](https://github.com/aliyun/terraform-provider-alicloud/issues/7062))
- data-source/alicloud_log_alert_resource: replace InitProjectAlertResource function. ([#7032](https://github.com/aliyun/terraform-provider-alicloud/issues/7032))
- docs: fix examples for adb, gpdb, mse, ros, service_mesh. ([#7020](https://github.com/aliyun/terraform-provider-alicloud/issues/7020))
- docs: modify subcategory for dfs. ([#7030](https://github.com/aliyun/terraform-provider-alicloud/issues/7030))
- docs: modify subcategory for ebs. ([#7031](https://github.com/aliyun/terraform-provider-alicloud/issues/7031))
- docs: Improved the document cloud_firewall_control_policy. ([#7051](https://github.com/aliyun/terraform-provider-alicloud/issues/7051))
- docs: improve the alicloud_nlb_load_balancer attribute address_ip_version. ([#7053](https://github.com/aliyun/terraform-provider-alicloud/issues/7053))
- docs: fmt for quotas_quota_applications. ([#7063](https://github.com/aliyun/terraform-provider-alicloud/issues/7063))

BUG FIXES:

- resource/alicloud_alb_server_group: Fixed the create, update error caused by field health_check_config. ([#7037](https://github.com/aliyun/terraform-provider-alicloud/issues/7037))
- resource/alicloud_oss_bucket_replication: Fix rule-id bug. ([#7041](https://github.com/aliyun/terraform-provider-alicloud/issues/7041))

## 1.218.0 (March 04, 2024)

- **New Resource:** `alicloud_api_gateway_instance` ([#6921](https://github.com/aliyun/terraform-provider-alicloud/issues/6921))
- **New Resource:** `alicloud_wafv3_defense_template` ([#7013](https://github.com/aliyun/terraform-provider-alicloud/issues/7013))
- **New Resource:** `alicloud_ebs_solution_instance` ([#7025](https://github.com/aliyun/terraform-provider-alicloud/issues/7025))

ENHANCEMENTS:

- resource/alicloud_gpdb_db_instance_plan: Improved alicloud_gpdb_db_instance_plan testcase. ([#6944](https://github.com/aliyun/terraform-provider-alicloud/issues/6944))
- resource/alicloud_lindorm_instance: Added retry strategy for error code OperationDenied.OrderProcessing, Instance.IsNotValid. ([#6997](https://github.com/aliyun/terraform-provider-alicloud/issues/6997))
- resource/alicloud_gpdb_instance: Added retry strategy for error code OperationDenied.OrderProcessing; Fixed the create error caused by state refresh. ([#7003](https://github.com/aliyun/terraform-provider-alicloud/issues/7003))
- resource/alicloud_common_bandwidth_package_attachment: add retry code for AddCommonBandwidthPackageIp. ([#7011](https://github.com/aliyun/terraform-provider-alicloud/issues/7011))
- resource/alicloud_ram_login_profile: Improved alicloud_ram_login_profile testcase. ([#7014](https://github.com/aliyun/terraform-provider-alicloud/issues/7014))
- resource/alicloud_resource_manager_account: update delete timeout to five minutes. ([#7018](https://github.com/aliyun/terraform-provider-alicloud/issues/7018))
- resource/alicloud_dfs_access_group: add new attribute create_time; resource/alicloud_dfs_access_rule: add new attribute create_time; resource/alicloud_dfs_file_system: add new attribute create_time, data_redundancy_type, storage_set_name; resource/alicloud_dfs_mount_point add new attribute alias_prefix, create_time; New Resource: alicloud_dfs_vsc_mount_point; resource/alicloud_dfs_mount_point: add new attribute alias_prefix. ([#7021](https://github.com/aliyun/terraform-provider-alicloud/issues/7021))
- resource/alicloud_nas_access_rule: add new attribute ipv6_source_cidr_ip; resource/alicloud_nas_access_group: optimized code implementation. ([#7023](https://github.com/aliyun/terraform-provider-alicloud/issues/7023))
- resource/alicloud_ens_image: modify timeout of create. ([#7024](https://github.com/aliyun/terraform-provider-alicloud/issues/7024))
- resource/alicloud_vpn_gateway: add new attribute disaster_recovery_internet_ip; data-source/alicloud_vpn_gateways: add new attribute disaster_recovery_internet_ip; data-source/alicloud_vpn_connections: fix attribute tunnel_options_specification. ([#7028](https://github.com/aliyun/terraform-provider-alicloud/issues/7028))
- docs: fix examples for arms, bationhost, bp_studio, cddc, cloud_firewall, cloud_moniter_service, cms, dbfs, dfs, drds, ecs, emrv2, vod, ons, sae. ([#7008](https://github.com/aliyun/terraform-provider-alicloud/issues/7008))
- docs: Fixed invalid links. ([#7010](https://github.com/aliyun/terraform-provider-alicloud/issues/7010))

BUG FIXES:

- resource/alicloud_db_instance: Fix RDS operation timeout. ([#7022](https://github.com/aliyun/terraform-provider-alicloud/issues/7022))
- data-source/alicloud_alb_rules: Fixed the panic error caused by type of rules.0.rule_actions.0.redirect_config.0.port. ([#6990](https://github.com/aliyun/terraform-provider-alicloud/issues/6990))

## 1.217.1 (February 27, 2024)

ENHANCEMENTS:

- resource/alicloud_nas_file_system: add retry code for update and delete operation. ([#6945](https://github.com/aliyun/terraform-provider-alicloud/issues/6945))
- resource/alicloud_threat_detection_honeypot_node: modify creating asynchronous timeout. ([#6947](https://github.com/aliyun/terraform-provider-alicloud/issues/6947))
- resource/alicloud_nlb_server_group: add new attributes tags; resource/alicloud_nlb_listener_additional_certificate_attachment: optimized code implementation; resource/alicloud_nlb_load_balancer: support new attributes ipv6_address_type, resource_group_id, security_group_ids; resource/alicloud_nlb_server_group_server_attachment: optimized code implementation; resource/alicloud_nlb_loadbalancer_common_bandwidth_package_attachment: optimized code implementation; resource/alicloud_nlb_security_policy: support resource_group_id modification; resource/alicloud_nlb_server_group: adds new attributes connection_drain_enabled, any_port_enabled, resource_group_id; resource/alicloud_nlb_server_group_server_attachment: optimized code implementation; resource/alicloud_nlb_listener: add new attributes tags; resource/alicloud_nlb_load_balancer_security_group_attachment: optimized code implementation. ([#6958](https://github.com/aliyun/terraform-provider-alicloud/issues/6958))
- resource/alicloud_ehpc_cluster: modify ValidateFunc. ([#6962](https://github.com/aliyun/terraform-provider-alicloud/issues/6962))
- resource/alicloud_adb_cluster: add retry code for ModifyDBClusterPayType. ([#6965](https://github.com/aliyun/terraform-provider-alicloud/issues/6965))
- resource/alicloud_eci_container_group: fix auto_match_image_cache. ([#6970](https://github.com/aliyun/terraform-provider-alicloud/issues/6970))
- resource/alicloud_iot_device_group: add error code for QueryDeviceGroupInfo. ([#6973](https://github.com/aliyun/terraform-provider-alicloud/issues/6973))
- resource/alicloud_eipanycast_anycast_eip_address: add retry code for ReleaseAnycastEipAddress. ([#6974](https://github.com/aliyun/terraform-provider-alicloud/issues/6974))
- resource/alicloud_cloud_connect_network: add retry code for CreateCloudConnectNetwork. ([#6976](https://github.com/aliyun/terraform-provider-alicloud/issues/6976))
- resource/alicloud_graph_database_db_instance: modify timeout while creating and updating. ([#6977](https://github.com/aliyun/terraform-provider-alicloud/issues/6977))
- resource/alicloud_mse_engine_namespace: add parameter for create, update and delete api. ([#6984](https://github.com/aliyun/terraform-provider-alicloud/issues/6984))
- resource/alicloud_router_interface: add retry code for delete api. ([#6987](https://github.com/aliyun/terraform-provider-alicloud/issues/6987))
- resource/alicloud_alb_load_balancer: mark attribute tags as Computed. ([#6992](https://github.com/aliyun/terraform-provider-alicloud/issues/6992))
- resource/alicloud_slb_load_balancer: mark attribute tags as Computed. ([#6995](https://github.com/aliyun/terraform-provider-alicloud/issues/6995))
- resource/alicloud_vpn_gateway: add new attribute ssl_vpn_internet_ip; data-source/alicloud_vpn_connections: add new attributes enable_tunnels_bgp, tunnel_options_specification; data-source/alicloud_vpn_gateways: add new attributes disaster_recovery_vswitch_id, vpn_type, tags, ssl_vpn_internet_ip, vswitch_id, resource_group_id. ([#7001](https://github.com/aliyun/terraform-provider-alicloud/issues/7001))
- resource/alicloud_ess_scalinggroup_vserver_groups: add retry error code. ([#7002](https://github.com/aliyun/terraform-provider-alicloud/issues/7002))
- resource/alicloud_ess_scaling_group: prolong delete timeout. ([#7004](https://github.com/aliyun/terraform-provider-alicloud/issues/7004))
- docs: fix examples for cdn, dbs, dcdn, dms, ess, fnf, kms, mhub, pvtz and sddp. ([#6929](https://github.com/aliyun/terraform-provider-alicloud/issues/6929))
- docs: fix examples for ecd, express_connect, fc, hbr. ([#6991](https://github.com/aliyun/terraform-provider-alicloud/issues/6991))
- docs: modify alicloud_ga_accelerators bandwidth_billing_type version info. ([#7006](https://github.com/aliyun/terraform-provider-alicloud/issues/7006))
- testcase: fix alicloud_threat_detection_vul_whitelist testcae. ([#6936](https://github.com/aliyun/terraform-provider-alicloud/issues/6936))
- testcase: fix alicloud_dcdn_domain testcae. ([#6937](https://github.com/aliyun/terraform-provider-alicloud/issues/6937))
- testcase: fix testcase for config_rule, config_compliance_pack, config_aggregate_compliance_pack. ([#6948](https://github.com/aliyun/terraform-provider-alicloud/issues/6948))
- testcase: fix testcase for cddc. ([#6950](https://github.com/aliyun/terraform-provider-alicloud/issues/6950))
- testcase: fix testcase for ecd. ([#6951](https://github.com/aliyun/terraform-provider-alicloud/issues/6951))
- testcase: fix testcase for alicloud_snat_entry. ([#6952](https://github.com/aliyun/terraform-provider-alicloud/issues/6952))
- testcase: fix testcase for alicloud_dts_synchronization_job, alicloud_dts_subscription_job. ([#6953](https://github.com/aliyun/terraform-provider-alicloud/issues/6953))
- testcase: fix testcase for alicloud_ros_stack_instance. ([#6954](https://github.com/aliyun/terraform-provider-alicloud/issues/6954))
- testcase: fix testcase for alicloud_ens_instance. ([#6955](https://github.com/aliyun/terraform-provider-alicloud/issues/6955))
- testcase: fix testcase for alicloud_das_switch_das_pro. ([#6956](https://github.com/aliyun/terraform-provider-alicloud/issues/6956))
- testcase: fix testcase for brain industrial. ([#6957](https://github.com/aliyun/terraform-provider-alicloud/issues/6957))
- testcase: fix testcase for ddosbgp. ([#6959](https://github.com/aliyun/terraform-provider-alicloud/issues/6959))
- testcase: fix testcase for ecs instance. ([#6961](https://github.com/aliyun/terraform-provider-alicloud/issues/6961))
- testcase: fix testcase for ga. ([#6963](https://github.com/aliyun/terraform-provider-alicloud/issues/6963))
- testcase: add sweeper for sae. ([#6964](https://github.com/aliyun/terraform-provider-alicloud/issues/6964))
- testcase: add sweeper for dbfs. ([#6966](https://github.com/aliyun/terraform-provider-alicloud/issues/6966))
- testcase: fix testcase for alicloud_common_bandwidth_package. ([#6967](https://github.com/aliyun/terraform-provider-alicloud/issues/6967))
- testcase: fix testcase for alicloud_api_gateway_api. ([#6968](https://github.com/aliyun/terraform-provider-alicloud/issues/6968))
- testcase: skip testcase for alicloud_service_catalog_provisioned_product. ([#6969](https://github.com/aliyun/terraform-provider-alicloud/issues/6969))
- testcase: fix testcase for alicloud_alb_load_balancer_common_bandwidth_package_attachment. ([#6971](https://github.com/aliyun/terraform-provider-alicloud/issues/6971))
- testcase: fix testcase for alicloud_actiontrail_trail. ([#6972](https://github.com/aliyun/terraform-provider-alicloud/issues/6972))
- testcase: fix testcase for alicloud_eais_instance. ([#6979](https://github.com/aliyun/terraform-provider-alicloud/issues/6979))
- testcase: fix testcase for alicloud_ddoscoo_instance. ([#6980](https://github.com/aliyun/terraform-provider-alicloud/issues/6980))
- testcase: fix sweeper for edas. ([#6981](https://github.com/aliyun/terraform-provider-alicloud/issues/6981))
- testcase: fix testcase for alicloud_ecs_dedicated_host. ([#6982](https://github.com/aliyun/terraform-provider-alicloud/issues/6982))
- testcase: fix testcase for emr. ([#6983](https://github.com/aliyun/terraform-provider-alicloud/issues/6983))
- testcase: fix testcase for alicloud_amqp_instance. ([#6985](https://github.com/aliyun/terraform-provider-alicloud/issues/6985))
- testcase: fix testcase for alicloud_express_connect_vbr_pconn_association. ([#6989](https://github.com/aliyun/terraform-provider-alicloud/issues/6989))
- testcase: fix testcase for alicloud_ga_listener. ([#6993](https://github.com/aliyun/terraform-provider-alicloud/issues/6993))
- testcase: fix testcase for alicloud_quotas_quota_application. ([#6994](https://github.com/aliyun/terraform-provider-alicloud/issues/6994))
- testcase: fix testcase for alicloud_ocean_base_instance. ([#7005](https://github.com/aliyun/terraform-provider-alicloud/issues/7005))

BUG FIXES:

- resource/alicloud_hbr_oss_backup_plan: fix bug while leave this property empty for field prefix. ([#6975](https://github.com/aliyun/terraform-provider-alicloud/issues/6975))

## 1.217.0 (February 02, 2024)

- **New Resource:** `alicloud_polardb_cluster_endpoint` ([#6923](https://github.com/aliyun/terraform-provider-alicloud/issues/6923))
- **New Resource:** `alicloud_polardb_primary_endpoint` ([#6923](https://github.com/aliyun/terraform-provider-alicloud/issues/6923))

ENHANCEMENTS:

- provider: improves the append user agent. ([#6930](https://github.com/aliyun/terraform-provider-alicloud/issues/6930))
- resource/alicloud_ess_eci_scaling_configuration: update active_deadline_seconds and container_group_name constriction. ([#6910](https://github.com/aliyun/terraform-provider-alicloud/issues/6910))
- resource/alicloud_eip_association: Added the field mode. ([#6922](https://github.com/aliyun/terraform-provider-alicloud/issues/6922))
- resource/alicloud_polardb_endpoint_address: Support modify custom endpoint public port. resource/alicloud_polardb_endpoint: Support modify custom endpoint private address, port. ([#6923](https://github.com/aliyun/terraform-provider-alicloud/issues/6923))
- resource/alicloud_cms_namespace: Improved alicloud_cms_namespace testcase. ([#6924](https://github.com/aliyun/terraform-provider-alicloud/issues/6924))
- resource/alicloud_eip_association: Added retry strategy for error code OperationFailed.EcsMigrating. ([#6931](https://github.com/aliyun/terraform-provider-alicloud/issues/6931))
- data-source/alicloud_cdn_service: add retry for cdn_service. ([#6917](https://github.com/aliyun/terraform-provider-alicloud/issues/6917))
- docs: Improves the provider index docs examples. ([#6926](https://github.com/aliyun/terraform-provider-alicloud/issues/6926))
- docs: fmt polardb_cluster_endpoint version number. ([#6928](https://github.com/aliyun/terraform-provider-alicloud/issues/6928))

## 1.216.0 (February 01, 2024)

- **New Resource:** `alicloud_ens_image` ([#6903](https://github.com/aliyun/terraform-provider-alicloud/issues/6903))
- **New Resource:** `alicloud_ens_disk_instance_attachment` ([#6903](https://github.com/aliyun/terraform-provider-alicloud/issues/6903))
- **New Resource:** `alicloud_ens_instance_security_group_attachment` ([#6903](https://github.com/aliyun/terraform-provider-alicloud/issues/6903))
- **New Resource:** `alicloud_vpc_ipv6_address` ([#6919](https://github.com/aliyun/terraform-provider-alicloud/issues/6919))
- **New Data Source:** `alicloud_vpn_gateway_zones` ([#6914](https://github.com/aliyun/terraform-provider-alicloud/issues/6914))

ENHANCEMENTS:

- resource/alicloud_vpn_gateway: add new attribute resource_group_id, disaster_recovery_vswitch_id, vpn_type, payment_type; resource/alicloud_vpn_customer_gateway: add new attribute customer_gateway_name, tags, create_time; resource/alicloud_vpn_connection: add new attribute auto_config_route, resource_group_id, tags, tunnel_options_specification. ([#6421](https://github.com/aliyun/terraform-provider-alicloud/issues/6421))
- resource/alicloud_cms_alarm: Added the field targets; Removed the field operator, statistics, threshold, triggered_count. ([#6825](https://github.com/aliyun/terraform-provider-alicloud/issues/6825))
- resource/alicloud_polardb_cluster: specify minor version upgrade. ([#6850](https://github.com/aliyun/terraform-provider-alicloud/issues/6850))
- resource/alicloud_ess_scaling_rule: add an attribute alarm_dimension. ([#6861](https://github.com/aliyun/terraform-provider-alicloud/issues/6861))
- resource/alicloud_ess_eci_scaling_configuration: active_deadline_seconds is greater than zero. ([#6866](https://github.com/aliyun/terraform-provider-alicloud/issues/6866))
- resource/alicloud_eci_container_group: add termination_grace_period_seconds; add containers.lifecycle_pre_stop_handler_exec. ([#6877](https://github.com/aliyun/terraform-provider-alicloud/issues/6877))
- resource/alicloud_ess_scaling_configuration: add instance_type_override. ([#6886](https://github.com/aliyun/terraform-provider-alicloud/issues/6886))
- resource/alicloud_ess_scaling_group: add launchTemplateOverride. ([#6887](https://github.com/aliyun/terraform-provider-alicloud/issues/6887))
- resource/alicloud_kms_instance: add new attribute log, log_storage, period. ([#6888](https://github.com/aliyun/terraform-provider-alicloud/issues/6888))
- resource/alicloud_ess_eci_scaling_configuration: Add lifecycle_pre_stop_handler_execs. ([#6897](https://github.com/aliyun/terraform-provider-alicloud/issues/6897))
- resource/alicloud_cen_transit_router_route_entry: add retry error code and optimized the waiting logic creating. ([#6901](https://github.com/aliyun/terraform-provider-alicloud/issues/6901))
- resource/alicloud_eip_address: add new attributes ip_address, instance_type, allocation_id. ([#6902](https://github.com/aliyun/terraform-provider-alicloud/issues/6902))
- resource/alicloud_ens_disk: modify convertEnsInstanceInstanceChargeTypeRequest; resource/alicloud_ens_eip: modify convertEnsInstanceInstanceChargeTypeRequest; resource/alicloud_ens_instance: add new attribute amount, auto_renew_period, auto_use_coupon, billing_cycle, force_stop, include_data_disks, ip_type, order_id, private_ip_address, vswitch_id. ([#6903](https://github.com/aliyun/terraform-provider-alicloud/issues/6903))
- resource/alicloud_eci_container_group: add spot_strategy; add spot_price_limit. ([#6904](https://github.com/aliyun/terraform-provider-alicloud/issues/6904))
- resource/alicloud_vpn_connection: modify attribute tunnel_options_specification. ([#6906](https://github.com/aliyun/terraform-provider-alicloud/issues/6906))
- resource/alicloud_kvstore_instance: Fixed the update error caused by security_ips error value; Removed the ForceNew for field shard_count; Supported for new action AddShardingNode, DeleteShardingNode. ([#6913](https://github.com/aliyun/terraform-provider-alicloud/issues/6913))
- resource/alicloud_vpn_connection: modify attribute type health_check_config.enable, bgp_config.enable; resource/alicloud_vpn_gateway: remove default value of auto_pay, modify attribute type of bandwidth; resource/alicloud_vpn_customer_gateway: modify attribute type of asn. ([#6915](https://github.com/aliyun/terraform-provider-alicloud/issues/6915))
- resource/alicloud_eipanycast_anycast_eip_address: support set resource_group_id while creating. ([#6919](https://github.com/aliyun/terraform-provider-alicloud/issues/6919))
- docs: fix examples. ([#6883](https://github.com/aliyun/terraform-provider-alicloud/issues/6883))
- docs: Improved the document ddoscoo_instance, ddoscoo_instances. ([#6889](https://github.com/aliyun/terraform-provider-alicloud/issues/6889))
- docs: Improved the document sag_qos_car example. ([#6898](https://github.com/aliyun/terraform-provider-alicloud/issues/6898))
- docs: modify ga endpoint_group description; modify subcategory of ehpc_cluster and ecs_image_component. ([#6899](https://github.com/aliyun/terraform-provider-alicloud/issues/6899))
- testcase: Fixed alicloud_slb_server_group test case. ([#6905](https://github.com/aliyun/terraform-provider-alicloud/issues/6905))
- testcase: Fixed Bastionhost test case. ([#6909](https://github.com/aliyun/terraform-provider-alicloud/issues/6909))

BUG FIXES:

- resource/alicloud_alikafka_sasl_user: Fixed the diff error caused by field type. ([#6895](https://github.com/aliyun/terraform-provider-alicloud/issues/6895))
- resource/alicloud_ram_saml_provider: Fixed the diff error caused by field encodedsaml_metadata_document. ([#6896](https://github.com/aliyun/terraform-provider-alicloud/issues/6896))

## 1.215.0 (January 19, 2024)

- **New Resource:** `alicloud_arms_grafana_workspace` ([#6835](https://github.com/aliyun/terraform-provider-alicloud/issues/6835))
- **New Resource:** `alicloud_express_connect_ec_failover_test_job` ([#6838](https://github.com/aliyun/terraform-provider-alicloud/issues/6838))
- **New Resource:** `alicloud_arms_synthetic_task` ([#6847](https://github.com/aliyun/terraform-provider-alicloud/issues/6847))
- **New Resource:** `alicloud_ebs_enterprise_snapshot_policy` ([#6854](https://github.com/aliyun/terraform-provider-alicloud/issues/6854))
- **New Resource:** `alicloud_ebs_enterprise_snapshot_policy_attachment` ([#6854](https://github.com/aliyun/terraform-provider-alicloud/issues/6854))
- **New Resource:** `alicloud_ebs_replica_group_drill` ([#6873](https://github.com/aliyun/terraform-provider-alicloud/issues/6873))
- **New Resource:** `alicloud_ebs_replica_pair_drill` ([#6873](https://github.com/aliyun/terraform-provider-alicloud/issues/6873))
- **New Resource:** `alicloud_cloud_monitor_service_enterprise_public` ([#6884](https://github.com/aliyun/terraform-provider-alicloud/issues/6884))
- **New Resource:** `alicloud_cloud_monitor_service_basic_public` ([#6884](https://github.com/aliyun/terraform-provider-alicloud/issues/6884))

ENHANCEMENTS:

- client: add oss client. ([#6836](https://github.com/aliyun/terraform-provider-alicloud/issues/6836))
- client: update sls pop endpoint to log endpoint. ([#6849](https://github.com/aliyun/terraform-provider-alicloud/issues/6849))
- client: oss client support argument sign_version. ([#6876](https://github.com/aliyun/terraform-provider-alicloud/issues/6876))
- provider: support provider new argument sign_version. ([#6874](https://github.com/aliyun/terraform-provider-alicloud/issues/6874))
- resource/alicloud_vpc: add 'DependencyViolation' error retry for vpc. ([#6798](https://github.com/aliyun/terraform-provider-alicloud/issues/6798))
- resource/alicloud_vswitch: add default delete timeout for vswitch. ([#6803](https://github.com/aliyun/terraform-provider-alicloud/issues/6803))
- resource/alicloud_eci_container_group: add containers.environment_vars.field_ref.field_path; add init_containers.environment_vars.field_ref.field_path; add security_context; add container.security_context.capability; add container.security_context.capability.run_as_user; add init_container.security_context.capability; add init_container.security_context.capability.run_as_user. ([#6813](https://github.com/aliyun/terraform-provider-alicloud/issues/6813))
- resource/alicloud_oos_application: add delete retry error code. ([#6819](https://github.com/aliyun/terraform-provider-alicloud/issues/6819))
- resource/alicloud_alidns_address_pool: add retry for alicloud_alidns_address_pool. ([#6826](https://github.com/aliyun/terraform-provider-alicloud/issues/6826))
- resource/alicloud_cdn_domain_new: modify the default timeout setting; resource/alicloud_cdn_domain_config: modify the default timeout setting. ([#6827](https://github.com/aliyun/terraform-provider-alicloud/issues/6827))
- resource/alicloud_ecs_image_component: adds new attributes. ([#6828](https://github.com/aliyun/terraform-provider-alicloud/issues/6828))
- resource/alicloud_cms_dynamic_tag_group: update CreateDynamicTagGroup to async. ([#6831](https://github.com/aliyun/terraform-provider-alicloud/issues/6831))
- resource/alicloud_mongodb_instance: Added the field effective_time. ([#6832](https://github.com/aliyun/terraform-provider-alicloud/issues/6832))
- resource/alicloud_cddc_dedicated_propre_host: adds new attribute auto_pay, internet_charge_type, internet_max_bandwidth_out, resource_group_id, tags, user_data, user_data_encoded. ([#6833](https://github.com/aliyun/terraform-provider-alicloud/issues/6833))
- resource/alicloud_ga_accelerator: Added retry strategy for error code StateError.Accelerator. ([#6837](https://github.com/aliyun/terraform-provider-alicloud/issues/6837))
- resource/alicloud_log_store: adds new attribute metering_mode. ([#6839](https://github.com/aliyun/terraform-provider-alicloud/issues/6839))
- resource/alicloud_polardb_database: CreateDataBase support accout_name&c_type&collate. data-source/alicloud_polardb_databases: CharacterSetName ToLower. ([#6840](https://github.com/aliyun/terraform-provider-alicloud/issues/6840))
- resource/alicloud_alb_server_group: add retry error code; resource/alicloud_alb_rule: validation for protocol and vpc_id while server_group_type is Fc. ([#6841](https://github.com/aliyun/terraform-provider-alicloud/issues/6841))
- resource/alicloud_ga_endpoint_group: Added the field health_check_enabled. ([#6844](https://github.com/aliyun/terraform-provider-alicloud/issues/6844))
- resource/alicloud_security_group: Removed the filed name validate limit. ([#6856](https://github.com/aliyun/terraform-provider-alicloud/issues/6856))
- resource/alicloud_ebs_enterprise_snapshot_policy_attachment category. ([#6857](https://github.com/aliyun/terraform-provider-alicloud/issues/6857))
- resource/alicloud_instance: add new type for system_disk_category;datasource/alicloud_instance_types: add new type for system_disk_category. ([#6860](https://github.com/aliyun/terraform-provider-alicloud/issues/6860))
- resource/alicloud_alb_listener: Added the field tags. ([#6865](https://github.com/aliyun/terraform-provider-alicloud/issues/6865))
- resource/alicloud_disk: add new type for category; datasource/alicloud_disks: add new type for category; resource/alicloud_ecs_disk: add new type for category; datasource/alicloud_ecs_disks: add new type for category, modify valiedation implementation. ([#6868](https://github.com/aliyun/terraform-provider-alicloud/issues/6868))
- resource/alicloud_alb_server_group: Supported protocol set to gRPC, and health_check_config.health_check_method set to POST. ([#6871](https://github.com/aliyun/terraform-provider-alicloud/issues/6871))
- resource/alicloud_cen_transit_router_route_entry: optimized the waiting logic for deleting and creating. ([#6872](https://github.com/aliyun/terraform-provider-alicloud/issues/6872))
- resource/alicloud_nlb_server_group: add new attributes any_port_enabled, connection_drain_enabled. ([#6881](https://github.com/aliyun/terraform-provider-alicloud/issues/6881))
- resource/alicloud_cen_transit_router_route_table: modify deleting asynchronous check pending time. ([#6882](https://github.com/aliyun/terraform-provider-alicloud/issues/6882))
- deprecate alicloud_log_oss_shipper, use alicloud_log_oss_export instead. ([#6823](https://github.com/aliyun/terraform-provider-alicloud/issues/6823))
- add common function convertTags. ([#6842](https://github.com/aliyun/terraform-provider-alicloud/issues/6842))
- docs: Improved the document ga_bandwidth_package. ([#6848](https://github.com/aliyun/terraform-provider-alicloud/issues/6848))
- docs: modify resource/alicloud_ebs_enterprise_snapshot_policy. ([#6857](https://github.com/aliyun/terraform-provider-alicloud/issues/6857))
- docs: modify netword_acl description. ([#6859](https://github.com/aliyun/terraform-provider-alicloud/issues/6859))
- docs: Improved the document ga_endpoint_group, ga_accelerators description. ([#6879](https://github.com/aliyun/terraform-provider-alicloud/issues/6879))
- testcase: fix cdn testcae. ([#6821](https://github.com/aliyun/terraform-provider-alicloud/issues/6821))
- testcase: fix service_mesh testcae. ([#6822](https://github.com/aliyun/terraform-provider-alicloud/issues/6822))
- testcase: fix express_connect testcae. ([#6829](https://github.com/aliyun/terraform-provider-alicloud/issues/6829))

BUG FIXES:

- resource/alicloud_mongodb_instance: Fixed spelling issues with method names; resource/alicloud_mongodb_sharding_instance: Fixed tde_status invalid error. ([#6809](https://github.com/aliyun/terraform-provider-alicloud/issues/6809))
- resource/alicloud_open_search_app_group: fix parameter name change for resource id. ([#6818](https://github.com/aliyun/terraform-provider-alicloud/issues/6818))
- resource/alicloud_log_store: fix attribute encrypt_conf.user_cmk_info while empty. ([#6843](https://github.com/aliyun/terraform-provider-alicloud/issues/6843))

## 1.214.1 (December 29, 2023)

ENHANCEMENTS:

- resource/alicloud_alikafka_instance: Added the field topic_num_of_buy, topic_used, topic_left, partition_used, partition_left, group_used, group_left, is_partition_buy. ([#6763](https://github.com/aliyun/terraform-provider-alicloud/issues/6763))
- resource/alicloud_dms_enterprise_instance: mark use_dsql as computed property; testcase: fix dms testcase. ([#6792](https://github.com/aliyun/terraform-provider-alicloud/issues/6792))
- resource/alicloud_alikafka_consumer_group: add deleting asynchronous status check; resource/alicloud_alikafka_topic: support 249 character for alikafka topic. ([#6794](https://github.com/aliyun/terraform-provider-alicloud/issues/6794))
- resource/alicloud_mongodb_sharding_instance: mark vswitch_id as Computed property. ([#6800](https://github.com/aliyun/terraform-provider-alicloud/issues/6800))
- resource/alicloud_ess_eci_scaling_configuration: add attributes: load_balancer_weight,ephemeral_storage,active_deadline_seconds,ipv6_address_count,image_snapshot_id,auto_match_image_cache,termination_grace_period_seconds,security_context_capability_adds,security_context_read_only_root_file_system,security_context_run_as_user,field_ref_field_path. ([#6801](https://github.com/aliyun/terraform-provider-alicloud/issues/6801))
- resource/alicloud_ess_scalinggroup_vserver_groups: remove clientToken for same error code. ([#6807](https://github.com/aliyun/terraform-provider-alicloud/issues/6807))
- resource/alicloud_log_store: adds new attributes. ([#6810](https://github.com/aliyun/terraform-provider-alicloud/issues/6810))
- docs: fix examples. ([#6795](https://github.com/aliyun/terraform-provider-alicloud/issues/6795))
- docs: Fixed Alikafka field's version error. ([#6797](https://github.com/aliyun/terraform-provider-alicloud/issues/6797))
- docs: modify resource/alicloud_log_store category. ([#6811](https://github.com/aliyun/terraform-provider-alicloud/issues/6811))
- testcase: add sweeper for eipanycast. ([#6793](https://github.com/aliyun/terraform-provider-alicloud/issues/6793))
- testcase: rename case name for alikafka. ([#6794](https://github.com/aliyun/terraform-provider-alicloud/issues/6794))
- testcase: fix redis testcae. ([#6799](https://github.com/aliyun/terraform-provider-alicloud/issues/6799))
- testcase: fix mongodb testcae. ([#6800](https://github.com/aliyun/terraform-provider-alicloud/issues/6800))
- testcase: fix mongodb testcae. ([#6805](https://github.com/aliyun/terraform-provider-alicloud/issues/6805))
- testcase: fix dms testcae. ([#6806](https://github.com/aliyun/terraform-provider-alicloud/issues/6806))
- testcase: fix mongodb testcae. ([#6815](https://github.com/aliyun/terraform-provider-alicloud/issues/6815))
- testcase: fix apigateway testcae. ([#6816](https://github.com/aliyun/terraform-provider-alicloud/issues/6816))

BUG FIXES:

- resource/alicloud_alikafka_instance: Fixed selected_zones invalid error. ([#6763](https://github.com/aliyun/terraform-provider-alicloud/issues/6763))
- resource/alicloud_vpc_peer_connection: Fixed the create bug caused by field bandwidth; Improved alicloud_vpc_peer_connection testcase. ([#6814](https://github.com/aliyun/terraform-provider-alicloud/issues/6814))

## 1.214.0 (December 22, 2023)

- **New Resource:** `alicloud_adb_lake_account` ([#6737](https://github.com/aliyun/terraform-provider-alicloud/issues/6737))
- **New Resource:** `alicloud_threat_detection_oss_scan_config` ([#6749](https://github.com/aliyun/terraform-provider-alicloud/issues/6749))
- **New Resource:** `alicloud_threat_detection_malicious_file_whitelist_config` ([#6749](https://github.com/aliyun/terraform-provider-alicloud/issues/6749))
- **New Resource:** `alicloud_realtime_compute_vvp_instance` ([#6758](https://github.com/aliyun/terraform-provider-alicloud/issues/6758))
- **New Resource:** `alicloud_quotas_template_applications` ([#6760](https://github.com/aliyun/terraform-provider-alicloud/issues/6760))
- **New Data Source:** `alicloud_quotas_template_applications` ([#6772](https://github.com/aliyun/terraform-provider-alicloud/issues/6772))

ENHANCEMENTS:

- client: update sls pop endpoint to log endpoint. ([#6779](https://github.com/aliyun/terraform-provider-alicloud/issues/6779))
- resource/resource/alicloud_alb_load_balancer: add computed tag for bandwidth_package_id; testcase: fix alb_listener_additional_certificate_attachment. ([#6585](https://github.com/aliyun/terraform-provider-alicloud/issues/6585))
- resource/alicloud_ddoscoo_instance: Added the field normal_bandwidth, normal_qps, product_plan, function_version. ([#6673](https://github.com/aliyun/terraform-provider-alicloud/issues/6673))
- resource/alicloud_polardb_account: add CreateAccount error retry;alicloud/resource_alicloud_polardb_account_test: add test kms_encrypted_password and kms_encryption_context. ([#6685](https://github.com/aliyun/terraform-provider-alicloud/issues/6685))
- resource/alicloud_ess_scaling_configuration: Update internet_max_bandwidth_out range. ([#6727](https://github.com/aliyun/terraform-provider-alicloud/issues/6727))
- resource/alicloud_adb_db_cluster_lake_version: modify delete asynchronous check time. ([#6737](https://github.com/aliyun/terraform-provider-alicloud/issues/6737))
- resource/alicloud_polardb_backup_policy: Data_level1_backup_retention_period support 3-30. ([#6747](https://github.com/aliyun/terraform-provider-alicloud/issues/6747))
- resource/alicloud_ddos_basic_threshold: Fixed alicloud_ddos_basic_threshold test case. ([#6761](https://github.com/aliyun/terraform-provider-alicloud/issues/6761))
- resource/alicloud_ocean_base_instance: add type for instance_class. ([#6767](https://github.com/aliyun/terraform-provider-alicloud/issues/6767))
- resource/alicloud_security_group: Added the filed name validate limit. ([#6778](https://github.com/aliyun/terraform-provider-alicloud/issues/6778))
- resource/alicloud_gpdb_instance: support specify parameter ssl_enabled while creating instance. ([#6784](https://github.com/aliyun/terraform-provider-alicloud/issues/6784))
- resource/alicloud_redis_tair_instance: ignore shard_count zero value while import. ([#6788](https://github.com/aliyun/terraform-provider-alicloud/issues/6788))
- resource/alicloud_redis_tair_instance: ignore shard_count zero value while import. ([#6790](https://github.com/aliyun/terraform-provider-alicloud/issues/6790))
- data-source/alicloud_arms_prometheis: add new attributes. ([#6752](https://github.com/aliyun/terraform-provider-alicloud/issues/6752))
- data-source/alicloud_vpn_gateways: modify auto_propagate as bool. ([#6770](https://github.com/aliyun/terraform-provider-alicloud/issues/6770))
- docs: fix examples. ([#6732](https://github.com/aliyun/terraform-provider-alicloud/issues/6732))
- docs: fix resource/ecs_prefix_list title. ([#6777](https://github.com/aliyun/terraform-provider-alicloud/issues/6777))
- docs: fix the docs example. ([#6785](https://github.com/aliyun/terraform-provider-alicloud/issues/6785))
- docs: modify resource/alicloud_resource_manager_saved_query description. ([#6786](https://github.com/aliyun/terraform-provider-alicloud/issues/6786))
- testcase: fix hbr test case. ([#6753](https://github.com/aliyun/terraform-provider-alicloud/issues/6753))
- testcase: Fixed alicloud_click_house_account test case. ([#6762](https://github.com/aliyun/terraform-provider-alicloud/issues/6762))
- testcase: Fixed Drds test case. ([#6765](https://github.com/aliyun/terraform-provider-alicloud/issues/6765))
- testcase: Fixed slb test case. ([#6766](https://github.com/aliyun/terraform-provider-alicloud/issues/6766))
- testcase: fix adb test case. ([#6768](https://github.com/aliyun/terraform-provider-alicloud/issues/6768))
- testcase: resource/alicloud_mns_topic_subscription add queue type case. ([#6771](https://github.com/aliyun/terraform-provider-alicloud/issues/6771))
- testcase: fix dbfs testcase. ([#6777](https://github.com/aliyun/terraform-provider-alicloud/issues/6777))
- testcase: Fixed ecs test case. ([#6781](https://github.com/aliyun/terraform-provider-alicloud/issues/6781))
- testcase: Fixed sls test case. ([#6782](https://github.com/aliyun/terraform-provider-alicloud/issues/6782))
- Revert "resource/alicloud_cs_kubernetes_permissions: fix create, read, update, delete bug; support import". ([#6769](https://github.com/aliyun/terraform-provider-alicloud/issues/6769))

BUG FIXES:

- resource/alicloud_rocketmq_instance: fix internet_spec property assignment dependency. ([#6773](https://github.com/aliyun/terraform-provider-alicloud/issues/6773))

## 1.213.1 (December 07, 2023)

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: modify tde and connection_string bug fixed ([#6729](https://github.com/aliyun/terraform-provider-alicloud/issues/6729))
- resource/alicloud_instance: add launchTemplateId, launchTemplateName, launchTemplateVersion. ([#6704](https://github.com/aliyun/terraform-provider-alicloud/issues/6704))
- resource/alicloud_dbfs_instance: add resource not found code. ([#6714](https://github.com/aliyun/terraform-provider-alicloud/issues/6714))
- resource/alicloud_cloud_firewall_address_book: Supported group_type set to ipv6, domain, port. ([#6718](https://github.com/aliyun/terraform-provider-alicloud/issues/6718))
- resource/alicloud_dcdn_domain_config: Fixed the create error caused by resource id. ([#6722](https://github.com/aliyun/terraform-provider-alicloud/issues/6722))
- resource/alicloud_resource_manager_resource_share: Added retry strategy. ([#6723](https://github.com/aliyun/terraform-provider-alicloud/issues/6723))
- resource/alicloud_alb_listener: add new attribute x_forwarded_for_client_source_ips_enabled, x_forwarded_for_client_source_ips_trusted; resource/alicloud_alb_rule: add new attribute per_ip_qps, response_header_config, response_status_code_config. ([#6724](https://github.com/aliyun/terraform-provider-alicloud/issues/6724))
- resource/alicloud_mongodb_instance: Added the field backup_retention_period. ([#6725](https://github.com/aliyun/terraform-provider-alicloud/issues/6725))
- resource/alicloud_dts_subscription_job: add paytype mapping; resource/alicloud_dts_synchronization_job: optimize validation function; resource/alicloud_dts_migration_job: optimize validation function; resource/alicloud_dts_job_monitor_rule: optimize validation function. ([#6731](https://github.com/aliyun/terraform-provider-alicloud/issues/6731))
- resource/alicloud_cen_transit_router_multicast_domain: Added retry strategy for error code Operation.Blocking; resource/alicloud_cen_transit_router_multicast_domain_member: Added error code IllegalParam.TransitRouterMulticastDomainId; resource/alicloud_cen_transit_router_multicast_domain_association: Added retry strategy for error code Operation.Blocking. ([#6734](https://github.com/aliyun/terraform-provider-alicloud/issues/6734))
- resource/alicloud_vpc_peer_connection: support bandwidth can be specified during creation. ([#6738](https://github.com/aliyun/terraform-provider-alicloud/issues/6738))
- resource/alicloud_db_instance: Add rds mysql HA switch ([#6655](https://github.com/aliyun/terraform-provider-alicloud/issues/6655))
- data-source/alicloud_ga_endpoint_groups: Added the field endpoint_group_ip_list. ([#6739](https://github.com/aliyun/terraform-provider-alicloud/issues/6739))
- data-source/alicloud_cloud_firewall_address_books: Supported group_type set to ipv6, domain, port. ([#6740](https://github.com/aliyun/terraform-provider-alicloud/issues/6740))
- docs: fix subcategory. ([#6721](https://github.com/aliyun/terraform-provider-alicloud/issues/6721))
- testcase: Fixed cen test case. ([#6730](https://github.com/aliyun/terraform-provider-alicloud/issues/6730))
- testcase: fix fc test case. ([#6733](https://github.com/aliyun/terraform-provider-alicloud/issues/6733))
- testcase: Fixed ClickHouse test case. ([#6741](https://github.com/aliyun/terraform-provider-alicloud/issues/6741))

BUG FIXES:

- resource/alicloud_security_center_service_linked_role: Fixed the sas endpoint error. ([#6728](https://github.com/aliyun/terraform-provider-alicloud/issues/6728))

## 1.213.0 (November 24, 2023)

- **New Resource:** `alicloud_arms_environment` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_arms_addon_release` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_arms_env_feature` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_arms_env_pod_monitor` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_arms_env_service_monitor` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_arms_env_custom_job` ([#6627](https://github.com/aliyun/terraform-provider-alicloud/issues/6627))
- **New Resource:** `alicloud_resource_manager_saved_query` ([#6659](https://github.com/aliyun/terraform-provider-alicloud/issues/6659))
- **New Resource:** `alicloud_threat_detection_image_event_operation` ([#6668](https://github.com/aliyun/terraform-provider-alicloud/issues/6668))
- **New Resource:** `alicloud_threat_detection_sas_trail` ([#6668](https://github.com/aliyun/terraform-provider-alicloud/issues/6668))
- **New Resource:** `alicloud_ens_snapshot` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_disk` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_network` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_vswitch` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_load_balancer` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_security_group` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_ens_eip` ([#6678](https://github.com/aliyun/terraform-provider-alicloud/issues/6678))
- **New Resource:** `alicloud_hologram_instance` ([#6682](https://github.com/aliyun/terraform-provider-alicloud/issues/6682))
- **New Data Source:** `alicloud_ga_endpoint_group_ip_address_cidr_blocks` ([#6661](https://github.com/aliyun/terraform-provider-alicloud/issues/6661))

ENHANCEMENTS:

- resource/alicloud_ess_scaling_group: on_demand_base_capacity and on_demand_percentage_above_base_capacity support set zero & spot_instance_pools value range form [0-10] to [1-10]. ([#6619](https://github.com/aliyun/terraform-provider-alicloud/issues/6619))
- resource/alicloud_instance: add new attribute network_interfaces. ([#6624](https://github.com/aliyun/terraform-provider-alicloud/issues/6624))
- resource/alicloud_ecs_network_interface: Add ipv4 prefix. ([#6637](https://github.com/aliyun/terraform-provider-alicloud/issues/6637))
- resource/alicloud_bastionhost_instance: check "enable_public_access" value before update. ([#6639](https://github.com/aliyun/terraform-provider-alicloud/issues/6639))
- resource/alicloud_slb_server_group: modify weight range to [0,100]. ([#6641](https://github.com/aliyun/terraform-provider-alicloud/issues/6641))
- resource/alicloud_gpdb_instance: Added the field master_cu; Removed the field master_node_num, private_ip_address. ([#6644](https://github.com/aliyun/terraform-provider-alicloud/issues/6644))
- resource/alicloud_privatelink_vpc_endpoint: add new attributes endpoint_type, protected_enabled, resource_group_id, tags, zone_private_ip_address_count; resource/alicloud_privatelink_vpc_endpoint_connection: optimized code implementation; resource/alicloud_privatelink_vpc_endpoint_service: add new attributes resource_group_id, service_resource_type, service_support_ipv6, tags, zone_affinity_enabled; resource/alicloud_privatelink_vpc_endpoint_service_resource: add new attributes zone_id; resource/alicloud_privatelink_vpc_endpoint_service_user: optimized code implementation; resource/alicloud_privatelink_vpc_endpoint_zone: add new attribute eni_ip; resource/alicloud_nlb_load_balancer: mark computed tag for attribute. ([#6647](https://github.com/aliyun/terraform-provider-alicloud/issues/6647))
- resource/alicloud_cen_transit_router_vpc_attachment: Added retry strategy for error code IncorrectStatus.VpcSwitch; Removed the field route_table_association_enabled, route_table_propagation_enabled. ([#6648](https://github.com/aliyun/terraform-provider-alicloud/issues/6648))
- resource/alicloud_dbfs_instance: add attributes advanced_features,fs_name,instance_type,used_scene. ([#6657](https://github.com/aliyun/terraform-provider-alicloud/issues/6657))
- resource/alicloud_security_group_rule: add prefix_list_id into ID. ([#6662](https://github.com/aliyun/terraform-provider-alicloud/issues/6662))
- resource/alicloud_pvtz_zone: add tags for pvtz_zone. ([#6663](https://github.com/aliyun/terraform-provider-alicloud/issues/6663))
- resource/alicloud_ga_endpoint_group: Added the field endpoint_group_ip_list. ([#6666](https://github.com/aliyun/terraform-provider-alicloud/issues/6666))
- resource/alicloud_vpc: add expected errors' retry; resource/alicloud_vpc_ipv6_gateway: add expected errors' retry. ([#6667](https://github.com/aliyun/terraform-provider-alicloud/issues/6667))
- resource/alicloud_fc_service: add tags attribute. ([#6679](https://github.com/aliyun/terraform-provider-alicloud/issues/6679))
- resource/alicloud_ga_custom_routing_endpoint_group: Improved alicloud_ga_custom_routing_endpoint_group testcase; resource/alicloud_ga_custom_routing_endpoint_group_destination: Added error code NotExist.Destination; resource/alicloud_ga_custom_routing_endpoint: Added error code NotExist.EndPointGroup; resource/alicloud_ga_custom_routing_endpoint_traffic_policy: Added error code NotExist.Policy. ([#6690](https://github.com/aliyun/terraform-provider-alicloud/issues/6690))
- resource/alicloud_polardb_cluster: Add maintain_time check, modification cluster protection lock. ([#6696](https://github.com/aliyun/terraform-provider-alicloud/issues/6696))
- resource/alicloud_cen_transit_router_vpc_attachment: Fixed the field route_table_association_enabled, route_table_propagation_enabled from Removed to Deprecated; resource/alicloud_gpdb_instance: Fixed the field master_node_num, private_ip_address from Removed to Deprecated. ([#6702](https://github.com/aliyun/terraform-provider-alicloud/issues/6702))
- docs: Fixed resource alicloud_log_dashboard document error. ([#6665](https://github.com/aliyun/terraform-provider-alicloud/issues/6665))
- docs: fix dms_enterprise_instance example. ([#6672](https://github.com/aliyun/terraform-provider-alicloud/issues/6672))
- docs: Fixed resource alicloud_gpdb_db_instance_plan document example error. ([#6689](https://github.com/aliyun/terraform-provider-alicloud/issues/6689))
- docs: Removed ecs document invalid link. ([#6691](https://github.com/aliyun/terraform-provider-alicloud/issues/6691))
- docs: fix block link. ([#6694](https://github.com/aliyun/terraform-provider-alicloud/issues/6694))
- docs: Improved the document ga_endpoint_group, ga_endpoint_group_ip_address_cidr_blocks description. ([#6703](https://github.com/aliyun/terraform-provider-alicloud/issues/6703))
- testcase: fix fc test case. ([#6650](https://github.com/aliyun/terraform-provider-alicloud/issues/6650))
- testcase: fix bss openapi service. ([#6652](https://github.com/aliyun/terraform-provider-alicloud/issues/6652))
- testcase: fix lindorm test case. ([#6656](https://github.com/aliyun/terraform-provider-alicloud/issues/6656))

BUG FIXES:

- resource/alicloud_log_project: fix illegal entry for GET request; resource/alicloud_fcv2_function: fix illegal entry for GET request and add content-md5 for request header. ([#6643](https://github.com/aliyun/terraform-provider-alicloud/issues/6643))
- resource/alicloud_cs_kubernetes_permissions: fix create, read, update, delete bug; support import. ([#6646](https://github.com/aliyun/terraform-provider-alicloud/issues/6646))
- resource/alicloud_instance: Fixed the diff error caused by field network_interfaces.0.network_interface_id. ([#6687](https://github.com/aliyun/terraform-provider-alicloud/issues/6687))
- data-source/alicloud_cloud_firewall_control_policies: Fixed the read invalid error when using an international account. ([#6653](https://github.com/aliyun/terraform-provider-alicloud/issues/6653))

## 1.212.0 (November 06, 2023)

- **New Resource:** `alicloud_rocketmq_instance` ([#6538](https://github.com/aliyun/terraform-provider-alicloud/issues/6538))
- **New Resource:** `alicloud_rocketmq_topic` ([#6538](https://github.com/aliyun/terraform-provider-alicloud/issues/6538))
- **New Resource:** `alicloud_rocketmq_consumer_group` ([#6538](https://github.com/aliyun/terraform-provider-alicloud/issues/6538))
- **New Resource:** `alicloud_threat_detection_client_file_protect` ([#6541](https://github.com/aliyun/terraform-provider-alicloud/issues/6541))
- **New Resource:** `alicloud_threat_detection_file_upload_limit` ([#6541](https://github.com/aliyun/terraform-provider-alicloud/issues/6541))
- **New Resource:** `alicloud_threat_detection_client_user_define_rule` ([#6541](https://github.com/aliyun/terraform-provider-alicloud/issues/6541))
- **New Resource:** `alicloud_cloud_monitor_service_monitoring_agent_process` ([#6591](https://github.com/aliyun/terraform-provider-alicloud/issues/6591))
- **New Resource:** `alicloud_cloud_monitor_service_group_monitoring_agent_process` ([#6595](https://github.com/aliyun/terraform-provider-alicloud/issues/6595))
- **New Resource:** `alicloud_ack_one_cluster` ([#6600](https://github.com/aliyun/terraform-provider-alicloud/issues/6600))
- **New Resource:** `alicloud_dms_enterprise_authority_template` ([#6605](https://github.com/aliyun/terraform-provider-alicloud/issues/6605))

ENHANCEMENTS:

- resource/alicloud_threat_detection_instance: add attributes: container_image_scan_new, product_type, rasp_count, sas_cspm, sas_cspm_switch. ([#6479](https://github.com/aliyun/terraform-provider-alicloud/issues/6479))
- resource/alicloud_ddoscoo_instance: Added the field edition_sale, address_type, bandwidth_mode and ip. ([#6546](https://github.com/aliyun/terraform-provider-alicloud/issues/6546))
- resource/alicloud_log_project: add new attribute resource_group_id. ([#6614](https://github.com/aliyun/terraform-provider-alicloud/issues/6614))
- resource/alicloud_privatelink_vpc_endpoint_service: add new attribute resource_group_id, service_resource_type, service_support_ipv6, zone_affinity_enabled. ([#6616](https://github.com/aliyun/terraform-provider-alicloud/issues/6616))
- resource/alicloud_service_mesh_service_mesh: add computed tag for attributes; data-source/alicloud_service_mesh_service_meshes: add new attribute kube_config. ([#6621](https://github.com/aliyun/terraform-provider-alicloud/issues/6621))
- resource/alicloud_mongodb_instance: Added the field encrypted, cloud_disk_encryption_key, encryptor_name, encryption_key, role_arn, backup_interval, snapshot_backup_type. ([#6631](https://github.com/aliyun/terraform-provider-alicloud/issues/6631))
- resource/alicloud_cs_managed_kubernetes: Supports support control plane log config; Changes attributes to ForceNew, including worker_vswitch_ids, security_group_id, is_enterprise_security_group, proxy_mode, pod_cidr, service_cidr, node_cidr_mask, security_group_id; Removes the deprecated attributes, like runtime, enable_ssh, rds_instances, exclude_autoscaler_nodes, worker_number, worker_instance_types, password, key_name, kms_encrypted_password, kms_encryption_context, worker_instance_charge_type, worker_period, worker_period_unit, worker_auto_renew, worker_auto_renew_period, worker_disk_category, worker_disk_size, worker_data_disks, node_name_mode, node_port_range, os_type, platform, image_id, cpu_policy, user_data, taints, worker_disk_performance_level, worker_disk_snapshot_policy_id, install_cloud_monitor, kube_config, availability_zone  ([#6618](https://github.com/aliyun/terraform-provider-alicloud/issues/6618))
- resource/alicloud_cs_kubernetes: Changes the attributes to ForceNew, like master_vswitch_ids, master_instance_types, master_disk_size, master_disk_category, master_instance_charge_type, master_period_unit, master_period, master_auto_renew, master_auto_renew_period, pod_cidr, service_cidr, node_cidr_mask; Removes the deprecated attributes, like exclude_autoscaler_nodes, worker_number, worker_vswitch_ids, worker_instance_types, worker_instance_charge_type, worker_period, worker_period_unit, worker_auto_renew, worker_auto_renew_period, worker_disk_category, worker_disk_size, worker_data_disks, node_port_range, cpu_policy, user_data, taints, worker_disk_performance_level, worker_disk_snapshot_policy_id, kube_config, availability_zone ([#6618](https://github.com/aliyun/terraform-provider-alicloud/issues/6618))
- data-source/alicloud_ddosbgp_instances: update sdk version ; resource/alicloud_ddosbgp_instance: update sdk version. ([#6615](https://github.com/aliyun/terraform-provider-alicloud/issues/6615))
- service_alicloud_ram.go: return all users after read request. ([#6609](https://github.com/aliyun/terraform-provider-alicloud/issues/6609))
- docs/alicloud_mongodb_instance: correct attribute retention_period's description. ([#6610](https://github.com/aliyun/terraform-provider-alicloud/issues/6610))
- docs: fix spelling errors. ([#6611](https://github.com/aliyun/terraform-provider-alicloud/issues/6611))
- docs: fix link. ([#6612](https://github.com/aliyun/terraform-provider-alicloud/issues/6612))
- docs/alicloud_cms_site_monitor: Imporves the example by adding options_json parameter. ([#6623](https://github.com/aliyun/terraform-provider-alicloud/issues/6623))
- docs: Improved sls example. ([#6625](https://github.com/aliyun/terraform-provider-alicloud/issues/6625))
- add SecurityToken for sls client. ([#6632](https://github.com/aliyun/terraform-provider-alicloud/issues/6632))

BUG FIXES:

- resource/alicloud_cms_group_metric_rule: Fixed cms TypeSet bug caused by tf sdk v1.17.2. ([#6528](https://github.com/aliyun/terraform-provider-alicloud/issues/6528))
- data-source/alicloud_cloud_firewall_control_policies: Fixes the unconvertible error when setting release. ([#6629](https://github.com/aliyun/terraform-provider-alicloud/issues/6629))

## 1.211.2 (October 20, 2023)

ENHANCEMENTS:

- resource/alicloud_service_mesh_service_mesh: add new attribute mesh_config.sidecar_injector.init_cni_configuration. ([#6566](https://github.com/aliyun/terraform-provider-alicloud/issues/6566))
- resource/alicloud_polardb_cluster: modify support hot_replica_mode;alicloud/resource_alicloud_polardb_cluster_test: modify support hot_replica_mode ([#6607](https://github.com/aliyun/terraform-provider-alicloud/issues/6607))
- resource/alicloud_ecs_disk: update attribute resource_group_id as computed; resource/alicloud_instance: set system disk attribute when change the image. ([#6573](https://github.com/aliyun/terraform-provider-alicloud/issues/6573))
- resource/alicloud_polardb_cluster: modify support setting lower_case_table_names parameter is zero. ([#6596](https://github.com/aliyun/terraform-provider-alicloud/issues/6596))
- resource/alicloud_alb_load_balancer: adds new attribute ipv6_address_type, bandwidth_package_id, address_ip_version and fixed an issue where logs could not be closed. ([#6601](https://github.com/aliyun/terraform-provider-alicloud/issues/6601))
- resource/alicloud_ecs_launch_template: add new attribute system_disk.encrypted. ([#6606](https://github.com/aliyun/terraform-provider-alicloud/issues/6606))
- resource/alicloud_db_readonly_instance: Fixed rds mysql readonly bug ([#6504](https://github.com/aliyun/terraform-provider-alicloud/issues/6504))
- data-source/alicloud_ram_users: modify list ram user request , resource/alicloud_ram_group: modify list ram user request, resource/alicloud_ram_group_membership_test: modify list ram user request, service_alicloud_ram : modify list ram user request. ([#6598](https://github.com/aliyun/terraform-provider-alicloud/issues/6598))
- docs: improve the alicloud_log_audit docs ([#6603](https://github.com/aliyun/terraform-provider-alicloud/issues/6603))
- docs: fix link. ([#6593](https://github.com/aliyun/terraform-provider-alicloud/issues/6593))
- docs: fix link. ([#6594](https://github.com/aliyun/terraform-provider-alicloud/issues/6594))
- docs: update pvtz_zone_attachment sample. ([#6602](https://github.com/aliyun/terraform-provider-alicloud/issues/6602))

BUG FIXES:

- resource/alicloud_alb_listener: Fixed alb TypeSet bug caused by tf sdk v1.17.2; resource/alicloud_alb_rule: Fixed alb TypeSet bug caused by tf sdk v 1.17.2. ([#6583](https://github.com/aliyun/terraform-provider-alicloud/issues/6583))
- data-source/alicloud_cloud_firewall_address_books: Fixed the read invalid error when using an international account. ([#6604](https://github.com/aliyun/terraform-provider-alicloud/issues/6604))

## 1.211.1 (October 16, 2023)

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: modify support steady state;alicloud/resource_alicloud_polardb_cluster_test: modify support steady state. ([#6557](https://github.com/aliyun/terraform-provider-alicloud/issues/6557))
- resource/alicloud_cms_event_rule: Added the field fc_parameters, sls_parameters, mns_parameters, contact_parameters, webhook_parameters, open_api_parameters. ([#6562](https://github.com/aliyun/terraform-provider-alicloud/issues/6562))
- resource/alicloud_adb_db_cluster_lake_version: Added the field resource_group_id, source_db_cluster_id, backup_set_id, restore_to_time, restore_type. ([#6568](https://github.com/aliyun/terraform-provider-alicloud/issues/6568))
- resource/alicloud_cloud_monitor_service_hybrid_double_write: Updated action DescribeHybridDoubleWriteForOutput to DescribeHybridDoubleWrite to fix read error. ([#6576](https://github.com/aliyun/terraform-provider-alicloud/issues/6576))
- resource/alicloud_redis_tair_instance: add new attribute storage_performance_level, storage_size_gb, tags. ([#6578](https://github.com/aliyun/terraform-provider-alicloud/issues/6578))
- resource/alicloud_cen_transit_router_vbr_attachment: add retry code. ([#6579](https://github.com/aliyun/terraform-provider-alicloud/issues/6579))
- docs: fix page anchor. ([#6580](https://github.com/aliyun/terraform-provider-alicloud/issues/6580))
- docs: fixed block link issue in the document. ([#6581](https://github.com/aliyun/terraform-provider-alicloud/issues/6581))
- docs: Fixes the invalid url link. ([#6586](https://github.com/aliyun/terraform-provider-alicloud/issues/6586))
- docs: Fixed invalid links. ([#6587](https://github.com/aliyun/terraform-provider-alicloud/issues/6587))
- docs: fixed block link issue in the document. ([#6588](https://github.com/aliyun/terraform-provider-alicloud/issues/6588))
- docs: fix link. ([#6589](https://github.com/aliyun/terraform-provider-alicloud/issues/6589))
- update links in document. ([#6582](https://github.com/aliyun/terraform-provider-alicloud/issues/6582))
- testcase: modify alicloud_ecs_network_interface_attachmemt, alicloud_ecs_invocation, alicloud_ecs_network_interface, alicloud_ecs_network_interface_permission, alicloud_ecs_key_pair_attachment, alicloud_auto_provisioning_group, alicloud_ecs_snapshot. ([#6565](https://github.com/aliyun/terraform-provider-alicloud/issues/6565))
- testcase: skip testcase in scdn. ([#6569](https://github.com/aliyun/terraform-provider-alicloud/issues/6569))

BUG FIXES:

- resource/alicloud_cs_kubernetes_addon: Fix addon resource status check bug; data-source/alicloud_cs_kubernetes_addons: Sort results. ([#6561](https://github.com/aliyun/terraform-provider-alicloud/issues/6561))
- resource/alicloud_ga_endpoint_group: Fixed the traffic_percentage error caused by modify other field. ([#6564](https://github.com/aliyun/terraform-provider-alicloud/issues/6564))
- resource/alicloud_havip_attachment: fix instance_id evaluation; resource/alicloud_route_table_attachment: fix vswitch_id evaluation; resource/alicloud_common_bandwidth_package_attachment: fix instance_id evaluation. ([#6567](https://github.com/aliyun/terraform-provider-alicloud/issues/6567))
- resource/alicloud_resource_manager_resource_directory: Fixed the delete error when status is Enabled. ([#6574](https://github.com/aliyun/terraform-provider-alicloud/issues/6574))
- service_alicloud_bss_open_api: update the error handle of QueryAvailableInstances. ([#6575](https://github.com/aliyun/terraform-provider-alicloud/issues/6575))

## 1.211.0 (September 28, 2023)

- **New Resource:** `alicloud_drds_polardbx_instance` ([#6554](https://github.com/aliyun/terraform-provider-alicloud/issues/6554))
- **New Resource:** `alicloud_gpdb_backup_policy` ([#6542](https://github.com/aliyun/terraform-provider-alicloud/issues/6542))
- **New Resource:** `alicloud_event_bridge_api_destination` ([#6555](https://github.com/aliyun/terraform-provider-alicloud/issues/6555))

ENHANCEMENTS:

- resource/alicloud_log_store: make attribute mode changable. ([#6488](https://github.com/aliyun/terraform-provider-alicloud/issues/6488))
- resource/alicloud_sae_application: Added the field php, image_pull_secrets, programming_language, command_args_v2, custom_host_alias_v2, oss_mount_descs_v2, config_map_mount_desc_v2, liveness_v2, readiness_v2, post_start_v2, pre_stop_v2, tomcat_config_v2, update_strategy_v2, nas_configs, kafka_configs, pvtz_discovery_svc. ([#6501](https://github.com/aliyun/terraform-provider-alicloud/issues/6501))
- resource/alicloud_cs_kubernetes_addon: skip delete system addon. ([#6509](https://github.com/aliyun/terraform-provider-alicloud/issues/6509))
- resource/alicloud_slb_listener: Improves the error message for the error InvalidParameter. ([#6512](https://github.com/aliyun/terraform-provider-alicloud/issues/6512))
- resource/alicloud_lindorm_instance: Added the field stream_engine_node_count and stream_engine_specification. ([#6513](https://github.com/aliyun/terraform-provider-alicloud/issues/6513))
- resource/alicloud_common_bandwidth_package_attachment: add new attribute ip_type; resource/alicloud_havip_attachment: optimized code implementation; resource/alicloud_vpc_network_acl_attachment: optimized code implementation; resource/alicloud_vpc_traffic_mirror_filter_egress_rule: add new attribute action; resource/alicloud_vpc_traffic_mirror_filter_ingress_rule: add new attribute action; resource/alicloud_route_table_attachment: optimized code implementation; resource/alicloud_vpc_ipv4_cidr_block: optimized code implementation; resource/alicloud_vpc_peer_connection_accepter: optimized code implementation; resource/alicloud_vpc_dhcp_options_set: add retry code. ([#6514](https://github.com/aliyun/terraform-provider-alicloud/issues/6514))
- resource/alicloud_ga_acl_attachment: Improved default create and delete timeout. ([#6516](https://github.com/aliyun/terraform-provider-alicloud/issues/6516))
- resource/alicloud_kvstore_instance: Ignores the period diff when payment type is PostPaid. ([#6518](https://github.com/aliyun/terraform-provider-alicloud/issues/6518))
- resource/alicloud_alb_listener_acl_attachment: add retry error code. ([#6530](https://github.com/aliyun/terraform-provider-alicloud/issues/6530))
- resource/alicloud_cs_kubernetes_node_pool: Improves the resource not found checking for the error code ErrorClusterNotFound. ([#6532](https://github.com/aliyun/terraform-provider-alicloud/issues/6532))
- resource/alicloud_service_mesh_service_mesh: Improves the waiting logic for the failed status; resource/alicloud_service_mesh_user_permission: Adds retry for the error InvalidOperation.Grant.NotRunning. ([#6535](https://github.com/aliyun/terraform-provider-alicloud/issues/6535))
- resource/alicloud_ga_basic_endpoint_group: Added error code NotExist.EndPointGroup; resource/alicloud_ga_basic_ip_set: Added error code NotExist.IpSet; resource/alicloud_ga_basic_accelerate_ip: Added error code NotExist.AccelerateIpId; resource/alicloud_ga_basic_endpoint: Added error code NotExist.EndPoints. ([#6536](https://github.com/aliyun/terraform-provider-alicloud/issues/6536))
- resource/alicloud_ram_user: Removes the attribute 'force' default value to fix the import diff error; resource/alicloud_ram_group: Removes the attribute 'force' default value to fix the import diff error; resource/alicloud_ram_policy: Removes the attribute 'force' default value to fix the import diff error; resource/alicloud_ram_role: Removes the attribute 'force' default value to fix the import diff error. ([#6537](https://github.com/aliyun/terraform-provider-alicloud/issues/6537))
- resource/alicloud_db_instance: Ignore ssl_action setting for serverless instance. ([#6547](https://github.com/aliyun/terraform-provider-alicloud/issues/6547))
- resource/alicloud_nlb_load_balancer_security_group_attachment: add retrycode. ([#6550](https://github.com/aliyun/terraform-provider-alicloud/issues/6550))
- data-source/alicloud_resource_manager_shared_resources: Added retry strategy; data-source/alicloud_resource_manager_shared_targets: Added retry strategy. ([#6496](https://github.com/aliyun/terraform-provider-alicloud/issues/6496))
- docs: Improves the docs example. ([#6473](https://github.com/aliyun/terraform-provider-alicloud/issues/6473))
- docs: Improves the rm docs example. ([#6478](https://github.com/aliyun/terraform-provider-alicloud/issues/6478))
- docs: Improves the docs example. ([#6482](https://github.com/aliyun/terraform-provider-alicloud/issues/6482))
- docs: Mark deprecated resource waf_instance,waf_domain. ([#6485](https://github.com/aliyun/terraform-provider-alicloud/issues/6485))
- docs: Improves the docs example. ([#6493](https://github.com/aliyun/terraform-provider-alicloud/issues/6493))
- docs: Improves the docs example. ([#6517](https://github.com/aliyun/terraform-provider-alicloud/issues/6517))
- docs: Adds alicloud network mirror setting docs. ([#6548](https://github.com/aliyun/terraform-provider-alicloud/issues/6548))
- docs: Improves the cdn domain docs. ([#6549](https://github.com/aliyun/terraform-provider-alicloud/issues/6549))

BUG FIXES:

- resource/alicloud_ess_scalinggroup: Fixes the BackendServer.configuring error when attaching vserver groups. ([#6508](https://github.com/aliyun/terraform-provider-alicloud/issues/6508))
- resource/alicloud_slb_listener: Fixes the VServerGroupId does not exist error when updating listener attribute. ([#6511](https://github.com/aliyun/terraform-provider-alicloud/issues/6511))
- resource/alicloud_db_backup_policy: Fixed setting for turning off log backup. ([#6515](https://github.com/aliyun/terraform-provider-alicloud/issues/6515))
- resource/alicloud_ssl_certificates_service_certificate: Fixed the cas endpoint error. ([#6524](https://github.com/aliyun/terraform-provider-alicloud/issues/6524))
- resource/alicloud_sae_grey_tag_route: Fixed sae TypeSet bug caused by tf sdk v1.17.2. ([#6526](https://github.com/aliyun/terraform-provider-alicloud/issues/6526))
- resource/alicloud_instance: Fixes the InvalidParameter error when modifying the instance auto_renew attribute. ([#6533](https://github.com/aliyun/terraform-provider-alicloud/issues/6533))
- resource/alicloud_kvstore_instance: Fixes the SSLEnabledStateExistsFault error after importing and applying. ([#6534](https://github.com/aliyun/terraform-provider-alicloud/issues/6534))
- resource/alicloud_nlb_load_balancer: Fixes the OperationDenied.ZoneMappingsNotChanged error when updating the resource zone_mappings. ([#6540](https://github.com/aliyun/terraform-provider-alicloud/issues/6540))
- resource/alicloud_config_compliance_pack: Fixed config TypeSet bug caused by tf sdk v1.17.2; resource/alicloud_config_aggregate_compliance_pack: Fixed config TypeSet bug caused by tf sdk v1.17.2. ([#6543](https://github.com/aliyun/terraform-provider-alicloud/issues/6543))
- resource/alicloud_mongodb_instance: Fixes the StorageTypeOrInstanceTypeNotSupported error when refreshing the resource state. ([#6551](https://github.com/aliyun/terraform-provider-alicloud/issues/6551))
- resource/alicloud_ecs_key_pair: Fixes the InvalidResourceGroup.NotFound error when resource_group_id is empty. ([#6552](https://github.com/aliyun/terraform-provider-alicloud/issues/6552))
- data-source/alicloud_cdn_service: Fixes the CdnServiceNotFound error. ([#6520](https://github.com/aliyun/terraform-provider-alicloud/issues/6520))

## 1.210.0 (September 15, 2023)

- **New Resource:** `alicloud_cloud_monitor_service_hybrid_double_write` ([#6386](https://github.com/aliyun/terraform-provider-alicloud/issues/6386))
- **New Resource:** `alicloud_kms_instance` ([#6432](https://github.com/aliyun/terraform-provider-alicloud/issues/6432))
- **New Resource:** `alicloud_kms_network_rule` ([#6432](https://github.com/aliyun/terraform-provider-alicloud/issues/6432))
- **New Resource:** `alicloud_kms_policy` ([#6432](https://github.com/aliyun/terraform-provider-alicloud/issues/6432))
- **New Resource:** `alicloud_kms_application_access_point` ([#6432](https://github.com/aliyun/terraform-provider-alicloud/issues/6432))
- **New Resource:** `alicloud_kms_client_key` ([#6432](https://github.com/aliyun/terraform-provider-alicloud/issues/6432))
- **New Resource:** `alicloud_ims_oidc_provider` ([#6471](https://github.com/aliyun/terraform-provider-alicloud/issues/6471))
- **New Resource:** `alicloud_cddc_dedicated_propre_host` ([#6472](https://github.com/aliyun/terraform-provider-alicloud/issues/6472))
- **New Resource:** `alicloud_event_bridge_connection` ([#6503](https://github.com/aliyun/terraform-provider-alicloud/issues/6503))
- **New Data Source:** `alicloud_arms_prometheus_monitorings` ([#6443](https://github.com/aliyun/terraform-provider-alicloud/issues/6443))

ENHANCEMENTS:

- resource/alicloud_polardb_cluster: added poladb db support proxy_type、proxy_class、loose_polar_log_bin;data-source/alicloud_polardb_node_classes: modified filter useless data;resource/alicloud_polardb_global_database_network: try again when a member exists;alicloud/connectivity/regions: create gdn strength setting availability zone; alicloud/diff_suppress_funcs: creation_category db_type. ([#6404](https://github.com/aliyun/terraform-provider-alicloud/issues/6404))
- resource/alicloud_oos_patch_baseline: rejected_patches, rejected_patches_action. ([#6459](https://github.com/aliyun/terraform-provider-alicloud/issues/6459))
- resource/alicloud_ocean_base_instance: add new attributes: disk_type, ob_version. ([#6460](https://github.com/aliyun/terraform-provider-alicloud/issues/6460))
- resource/alicloud_ga_endpoint_group: Improved default create and delete timeout. ([#6461](https://github.com/aliyun/terraform-provider-alicloud/issues/6461))
- resource/alicloud_ga_ip_set: Improved default create and delete timeout. ([#6462](https://github.com/aliyun/terraform-provider-alicloud/issues/6462))
- resource/alicloud_ga_listener: Improved default create and delete timeout. ([#6463](https://github.com/aliyun/terraform-provider-alicloud/issues/6463))
- resource/alicloud_ga_forwarding_rule: Improved default create and delete timeout. ([#6464](https://github.com/aliyun/terraform-provider-alicloud/issues/6464))
- resource/alicloud_ots_instance: Upgrade openapi version. ([#6466](https://github.com/aliyun/terraform-provider-alicloud/issues/6466))
- resource/alicloud_cddc_dedicated_host_group: modify attribute engine to supports more type. ([#6472](https://github.com/aliyun/terraform-provider-alicloud/issues/6472))
- resource/alicloud_common_bandwidth_package_attachment: Improves the resource creating and avoid happened IpInstanceId.AlreadyInBandwidthPackage error. ([#6480](https://github.com/aliyun/terraform-provider-alicloud/issues/6480))
- resource/alicloud_ga_endpoint_group: Added retry strategy for error code NotActive.Listener. ([#6483](https://github.com/aliyun/terraform-provider-alicloud/issues/6483))
- resource/alicloud_instance: Adds new output attribute system_disk_id, and fixes the resource not found error when there is missing system disk; resource/alicloud_ecs_instance_set: Fixes the resource not found error when there is missing system disk. ([#6498](https://github.com/aliyun/terraform-provider-alicloud/issues/6498))
- data-source/alicloud_wafv3_domains: Fixed the panic error. ([#6454](https://github.com/aliyun/terraform-provider-alicloud/issues/6454))
- data-source/alicloud_fc_service: Improves the response checking when the account is opened. ([#6489](https://github.com/aliyun/terraform-provider-alicloud/issues/6489))
- data-source/alicloud_hbr_service: Update endpoint to fix the service unavailable issue. ([#6491](https://github.com/aliyun/terraform-provider-alicloud/issues/6491))
- docs: Improves the docs example. ([#6434](https://github.com/aliyun/terraform-provider-alicloud/issues/6434))
- docs: Improves the sddp,swas docs example. ([#6453](https://github.com/aliyun/terraform-provider-alicloud/issues/6453))
- docs: Improves the docs example. ([#6457](https://github.com/aliyun/terraform-provider-alicloud/issues/6457))
- docs: Improves the alicloud_resource_manager_resource_groups docs. ([#6487](https://github.com/aliyun/terraform-provider-alicloud/issues/6487))
- docs: polardb_accounts.html.markdown;polardb_clusters.html.markdown;polardb_databases.html.markdown;polardb_endpoints.html.markdown;polardb_global_database_networks_html.markdown. ([#6495](https://github.com/aliyun/terraform-provider-alicloud/issues/6495))
- testcase: add cross-border use case for cen_tranist_router_peer_attachment. ([#6455](https://github.com/aliyun/terraform-provider-alicloud/issues/6455))
- testcase: Adds or improves sweeper testcase for ssl_certificate_service_certificate and the resource group. ([#6468](https://github.com/aliyun/terraform-provider-alicloud/issues/6468))
- client: improves the kvstore endpoints and its resources ([#6506](https://github.com/aliyun/terraform-provider-alicloud/issues/6506))

BUG FIXES:

- resource/alicloud_ess_scalinggroup: Fixes the BackendServer.configuring error when attaching vserver groups ([#6058](https://github.com/aliyun/terraform-provider-alicloud/issues/6058))
- resource/alicloud_dts_synchronization_job: Fixes the DTS.Msg.OperationDenied.JobStatusModifying error when updating it [[#6481](https://github.com/aliyun/terraform-provider-alicloud/issues/6481)] 
- resource/alicloud_kvstore_instance: Fixes the diff error from attribute instance_class. ([#6440](https://github.com/aliyun/terraform-provider-alicloud/issues/6440))
- datasource/alicloud_cs_kubernetes_addons: Fixes reading latest addon config error. ([#6262](https://github.com/aliyun/terraform-provider-alicloud/issues/6262))
- data-source/alicloud_cdn_service: Fixes the CdnServiceNotFoundError error. ([#6467](https://github.com/aliyun/terraform-provider-alicloud/issues/6467))

## 1.209.1 (August 28, 2023)

ENHANCEMENTS:

- resource/alicloud_cloud_firewall_instance: Adds new attributes cfw_account and account_number, and removes the attribute cfw_service ([#6451](https://github.com/aliyun/terraform-provider-alicloud/issues/6451))
- resource/alicloud_wafv3_domain: Fixes the panic error when importing ([#6450](https://github.com/aliyun/terraform-provider-alicloud/issues/6450))
- resource/alicloud_db_instance: Added the field direction and pg set kernel small version upgrade method and fixed enable TDE; resource/alicloud_db_readonly_instance: Added the field direction. ([#6379](https://github.com/aliyun/terraform-provider-alicloud/issues/6379))
- resource/alicloud_ga_additional_certificate: Removed the ForceNew for field certificate_id; Supported for new action UpdateAdditionalCertificateWithListener. ([#6401](https://github.com/aliyun/terraform-provider-alicloud/issues/6401))
- resource/alicloud_resource_manager_service_linked_role: Waiting for the resource deleting finished. ([#6410](https://github.com/aliyun/terraform-provider-alicloud/issues/6410))
- resource/alicloud_hbr_vault: Removed the field redundancy_type. ([#6412](https://github.com/aliyun/terraform-provider-alicloud/issues/6412))
- resource/alicloud_fcv2_function: Adds a retry error code for concurrency. ([#6430](https://github.com/aliyun/terraform-provider-alicloud/issues/6430))
- resource/alicloud_oss_bucket: lifecycle_rule supports filter. ([#6445](https://github.com/aliyun/terraform-provider-alicloud/issues/6445))
- data-source/alicloud_db_instances: Adds attribute host_instance_infos is used to display high availability modes and data replication methods. ([#6435](https://github.com/aliyun/terraform-provider-alicloud/issues/6435))
- data-source/alicloud_ga_custom_routing_endpoint_traffic_policies: Fixed test cases. ([#6446](https://github.com/aliyun/terraform-provider-alicloud/issues/6446))
- docs: add log index for fc service/function doc. ([#6368](https://github.com/aliyun/terraform-provider-alicloud/issues/6368))
- docs: Improves the vpc docs example. ([#6392](https://github.com/aliyun/terraform-provider-alicloud/issues/6392))
- docs: Improves the sae docs example. ([#6405](https://github.com/aliyun/terraform-provider-alicloud/issues/6405))
- docs: Improves the sag docs example. ([#6411](https://github.com/aliyun/terraform-provider-alicloud/issues/6411))
- docs: Improves the cr docs example. ([#6416](https://github.com/aliyun/terraform-provider-alicloud/issues/6416))
- docs: Improves the cddc docs example. ([#6417](https://github.com/aliyun/terraform-provider-alicloud/issues/6417))
- docs: Improves the ddos docs example. ([#6424](https://github.com/aliyun/terraform-provider-alicloud/issues/6424))
- docs: Improves the db docs example. ([#6429](https://github.com/aliyun/terraform-provider-alicloud/issues/6429))
- docs: Improves the docs example. ([#6441](https://github.com/aliyun/terraform-provider-alicloud/issues/6441))

BUG FIXES:

- resource/alicloud_oss_bucket_object: Fixed double check error. ([#6399](https://github.com/aliyun/terraform-provider-alicloud/issues/6399))
- resource/alicloud_ecd_bundle: Fixed the description no value error caused by modify other field. ([#6408](https://github.com/aliyun/terraform-provider-alicloud/issues/6408))
- resource/alicloud_cloud_firewall_address_book: Fixed the create, read, update, delete invalid error when using an international account. ([#6419](https://github.com/aliyun/terraform-provider-alicloud/issues/6419))
- resource/alicloud_ga_custom_routing_endpoint_traffic_policy: Fixed test cases. ([#6431](https://github.com/aliyun/terraform-provider-alicloud/issues/6431))
- resource/alicloud_cloud_firewall_vpc_firewall_cen: Fixed the create, read, update, delete invalid error when using an international account. ([#6433](https://github.com/aliyun/terraform-provider-alicloud/issues/6433))
- resource/alicloud_cloud_firewall_vpc_firewall_control_policy: Fixed the create, read, update, delete invalid error when using an international account. ([#6437](https://github.com/aliyun/terraform-provider-alicloud/issues/6437))
- resource/alicloud_cloud_firewall_vpc_firewall: Fixed the create, read, update, delete invalid error when using an international account. ([#6448](https://github.com/aliyun/terraform-provider-alicloud/issues/6448))

## 1.209.0 (August 08, 2023)

- **New Resource:** `alicloud_tag_meta_tag` ([#6384](https://github.com/aliyun/terraform-provider-alicloud/issues/6384))
- **New Resource:** `alicloud_arms_prometheus_monitoring` ([#6351](https://github.com/aliyun/terraform-provider-alicloud/issues/6351))
- **New Resource:** `alicloud_nlb_loadbalancer_common_bandwidth_package_attachment` ([#6365](https://github.com/aliyun/terraform-provider-alicloud/issues/6365))
- **New Resource:** `alicloud_nlb_listener_additional_certificate_attachment` ([#6365](https://github.com/aliyun/terraform-provider-alicloud/issues/6365))
- **New Data Source:** `alicloud_vpc_flow_log_service` ([#6354](https://github.com/aliyun/terraform-provider-alicloud/issues/6354))
- **New Data Source:** `alicloud_rds_class_details` ([#6359](https://github.com/aliyun/terraform-provider-alicloud/issues/6359))

ENHANCEMENTS:

- client: Improves the getting endpoint for resource manager and das. ([#6394](https://github.com/aliyun/terraform-provider-alicloud/issues/6394))
- resource/alicloud_arms_remote_write: support remote_write_yaml yaml format. ([#6351](https://github.com/aliyun/terraform-provider-alicloud/issues/6351))
- resource/alicloud_nlb_load_balancer: modify attribute bandwidth_package_id; resource/alicloud_nlb_listener: add retry code while removing listener. ([#6365](https://github.com/aliyun/terraform-provider-alicloud/issues/6365))
- resource/alicloud_oss_bucket: lifecycle_rule supports tag. ([#6372](https://github.com/aliyun/terraform-provider-alicloud/issues/6372))
- resource/alicloud_oss_bucket: Supports DeepColdArchive storage class. ([#6377](https://github.com/aliyun/terraform-provider-alicloud/issues/6377))
- resource/alicloud_cs_autoscaling_config: support new params. ([#6389](https://github.com/aliyun/terraform-provider-alicloud/issues/6389))
- resource/alicloud_alb_listener: Added retry stragety for error code VipStatusNotSupport. ([#6391](https://github.com/aliyun/terraform-provider-alicloud/issues/6391))
- docs: Improves the edas docs example. ([#6376](https://github.com/aliyun/terraform-provider-alicloud/issues/6376))
- docs: Improves the expressconnect docs example. ([#6380](https://github.com/aliyun/terraform-provider-alicloud/issues/6380))
- docs: Improves the sso docs example. ([#6381](https://github.com/aliyun/terraform-provider-alicloud/issues/6381))
- docs: Improves the csg docs example. ([#6385](https://github.com/aliyun/terraform-provider-alicloud/issues/6385))

BUG FIXES:

- resource/alicloud_ram_user: Refactored resourceAlicloudRamUserUpdate; Fixed field update diff error. ([#6382](https://github.com/aliyun/terraform-provider-alicloud/issues/6382))
- resource/alicloud_polardb_cluster: Fixes the panic error caused by missing TDERegion. ([#6390](https://github.com/aliyun/terraform-provider-alicloud/issues/6390))

## 1.208.1 (July 31, 2023)

ENHANCEMENTS:

- resource/alicloud_elasticsearch_instance: Supported auto renewal param auto_renew and auto_renew_duration for Elasticsearch Instance;data-source/alicloud_elasticsearch_zones: Add retry request. ([#6281](https://github.com/aliyun/terraform-provider-alicloud/issues/6281))
- resource/alicloud_ga_accelerator: Added the field payment_type, cross_border_mode, cross_border_status, promotion_option_no. ([#6330](https://github.com/aliyun/terraform-provider-alicloud/issues/6330))
- resource/alicloud_oss_bucket: Added the filed allow_same_action_overlap. ([#6338](https://github.com/aliyun/terraform-provider-alicloud/issues/6338))
- resource/alicloud_polardb_cluster: polardb db supports upgrading minor version. ([#6348](https://github.com/aliyun/terraform-provider-alicloud/issues/6348))
- resource/alicloud_ga_basic_accelerator: Added the field payment_type, cross_border_status, promotion_option_no. ([#6349](https://github.com/aliyun/terraform-provider-alicloud/issues/6349))
- resource/alicloud_nas_mount_target: add parameter vpc_id, network_type for completing the API parameters. ([#6355](https://github.com/aliyun/terraform-provider-alicloud/issues/6355))
- resource/alicloud_oss_bucket: Supports access monitor. ([#6360](https://github.com/aliyun/terraform-provider-alicloud/issues/6360))
- resource/alicloud_eipanycast_anycast_eip_address_attachment: add new attribute association_mode, pop_locations; resource/alicloud_instance: add new attribute network_interface_id; resource/alicloud_eipanycast_anycast_eip_address: add new attribute resource_group_id. ([#6361](https://github.com/aliyun/terraform-provider-alicloud/issues/6361))
- resource/alicloud_oss_bucket: use validation functions in provider. ([#6363](https://github.com/aliyun/terraform-provider-alicloud/issues/6363))
- resource/alicloud_ram_*: add the retry for flow control. ([#6366](https://github.com/aliyun/terraform-provider-alicloud/issues/6366))
- data-source/alicloud_ram_*: add the retry for flow control. ([#6373](https://github.com/aliyun/terraform-provider-alicloud/issues/6373))
- resource/alicloud_vswitch: modify ipv6_cidr_block; resource/alicloud_eip_address: optimize resource status determination; resource/alicloud_vpc_ha_vip: optimize test case. ([#6374](https://github.com/aliyun/terraform-provider-alicloud/issues/6374))
- resource/alicloud_event_bridge_rule: Supported type set to acs.alikafka, acs.api.destination, acs.arms.loki, acs.datahub, acs.eventbridge.olap, acs.eventbus.SLSCloudLens, acs.fnf, acs.k8s, acs.openapi, acs.rds.mysql, acs.sae, acs.sls, mysql. ([#6375](https://github.com/aliyun/terraform-provider-alicloud/issues/6375))
- docs: Improves the ack docs example. ([#6333](https://github.com/aliyun/terraform-provider-alicloud/issues/6333))
- docs: Improves the dcdn docs example. ([#6342](https://github.com/aliyun/terraform-provider-alicloud/issues/6342))
- docs: Improves the dbfs docs example. ([#6353](https://github.com/aliyun/terraform-provider-alicloud/issues/6353))
- docs: Improves the rds docs example. ([#6356](https://github.com/aliyun/terraform-provider-alicloud/issues/6356))

BUG FIXES:

- resource/alicloud_oss_bucket: corrects the transitions.storage_class to required. ([#6344](https://github.com/aliyun/terraform-provider-alicloud/issues/6344))
- resource/alicloud_gpdb_instance: Fixed ssl_enabled invalid error during creation. ([#6357](https://github.com/aliyun/terraform-provider-alicloud/issues/6357))
- resource/alicloud_instance: Fixes the attribute auto_release_time inconsistent issue, and Improves the user_data setting. ([#6358](https://github.com/aliyun/terraform-provider-alicloud/issues/6358))
- resource/alicloud_alb_server_group: optimized attribute servers. ([#6367](https://github.com/aliyun/terraform-provider-alicloud/issues/6367))
- resource/alicloud_event_bridge_event_bus: Improves the validation for the attribute event_bus_name; resource/alicloud_event_bridge_event_source: Fixes the diff error caused by attribute linked_external_source. ([#6370](https://github.com/aliyun/terraform-provider-alicloud/issues/6370))

## 1.208.0 (July 21, 2023)

- **New Resource:** `alicloud_ens_instance` ([#6266](https://github.com/aliyun/terraform-provider-alicloud/issues/6266))
- **New Resource:** `alicloud_fcv2_function` ([#6280](https://github.com/aliyun/terraform-provider-alicloud/issues/6280))
- **New Resource:** `alicloud_vpc_gateway_endpoint` ([#6309](https://github.com/aliyun/terraform-provider-alicloud/issues/6309))
- **New Resource:** `alicloud_vpc_gateway_endpoint_route_table_attachment` ([#6319](https://github.com/aliyun/terraform-provider-alicloud/issues/6319))

ENHANCEMENTS:

- provider: Improves the error message when missing credential. ([#6316](https://github.com/aliyun/terraform-provider-alicloud/issues/6316))
- resource/alicloud_ssl_certificates_service_certificate: Fixes the creating bug that resource region does not match template specified. ([#6299](https://github.com/aliyun/terraform-provider-alicloud/issues/6299))
- resource/alicloud_ddoscoo_domain_resource: Added the field ocsp_enabled. ([#6301](https://github.com/aliyun/terraform-provider-alicloud/issues/6301))
- resource/alicloud_db_instance: Added the field role_arn. ([#6302](https://github.com/aliyun/terraform-provider-alicloud/issues/6302))
- resource/alicloud_resource_manager_shared_resource: Supported resource_type set to KMSInstance. ([#6306](https://github.com/aliyun/terraform-provider-alicloud/issues/6306))
- resource/alicloud_ecs_disk: Fixes the setting delete_with_instance=false does not work bug when creating a subscription disk. ([#6308](https://github.com/aliyun/terraform-provider-alicloud/issues/6308))
- resource/alicloud_bastionhost_instance: Fixes the ResourceNotFound error when using international account. ([#6310](https://github.com/aliyun/terraform-provider-alicloud/issues/6310))
- resource/alicloud_rds_upgrade_db_instance: fixes bugs in enabling SSL and modifying resource groups. ([#6311](https://github.com/aliyun/terraform-provider-alicloud/issues/6311))
- resource/alicloud_kvstore_instance: Added the field shard_count. ([#6312](https://github.com/aliyun/terraform-provider-alicloud/issues/6312))
- resource/alicloud_adb_db_cluster: Improves the setting db_cluster_version by api DescribeDBClusterAttribute. ([#6320](https://github.com/aliyun/terraform-provider-alicloud/issues/6320))
- resource/alicloud_db_instance: fixes serverless enable disable delete protection. ([#6325](https://github.com/aliyun/terraform-provider-alicloud/issues/6325))
- resource/alicloud_db_instance: fixes setting table name case sensitive field db_is_ignore_case invalid. ([#6329](https://github.com/aliyun/terraform-provider-alicloud/issues/6329))
- resource/alicloud_eipanycast_anycast_eip_address: add new attributes: tags, create_time. ([#6335](https://github.com/aliyun/terraform-provider-alicloud/issues/6335))
- resource/alicloud_ga_bandwidth_package: Added the field promotion_option_no. ([#6336](https://github.com/aliyun/terraform-provider-alicloud/issues/6336))
- resource/alicloud_eci_container_group: Supported multiple vswitch_id for ECI. ([#6341](https://github.com/aliyun/terraform-provider-alicloud/issues/6341))
- resource/alicloud_cs_managed_kubernetes: change install_cloud_monitor to Computed; resource/alicloud_cs_kubernetes_node_pool: support new node name mode ([#6294](https://github.com/aliyun/terraform-provider-alicloud/issues/6294))
- docs: Improves the apigateway docs example. ([#6293](https://github.com/aliyun/terraform-provider-alicloud/issues/6293))
- docs: Improves the docs example. ([#6303](https://github.com/aliyun/terraform-provider-alicloud/issues/6303))
- docs: Improves the arms docs example. ([#6305](https://github.com/aliyun/terraform-provider-alicloud/issues/6305))
- docs: Improves the bastionhost docs example. ([#6307](https://github.com/aliyun/terraform-provider-alicloud/issues/6307))
- docs: Improves the cms docs example. ([#6326](https://github.com/aliyun/terraform-provider-alicloud/issues/6326))
- docs: Improves the config docs example. ([#6328](https://github.com/aliyun/terraform-provider-alicloud/issues/6328))

## 1.207.2 (July 07, 2023)

ENHANCEMENTS:

- provider: enlarges the configure parameter configuration_source value length to 128. ([#6286](https://github.com/aliyun/terraform-provider-alicloud/issues/6286))
- resource/alicloud_polardb_backup_policy: fix updating attribute data_level1_backup_retention_period does not work bug. ([#6254](https://github.com/aliyun/terraform-provider-alicloud/issues/6254))
- resource/alicloud_gpdb_instance: Added the field encryption_type, encryption_key and vector_configuration_status. ([#6268](https://github.com/aliyun/terraform-provider-alicloud/issues/6268))
- resource/alicloud_rds_clone_db_instance: add retry; resource/alicloud_rds_account: add retry; resource/alicloud_rds_backup: add retry. ([#6271](https://github.com/aliyun/terraform-provider-alicloud/issues/6271))
- resource/alicloud_db_database: add retry; resource/alicloud_rds_upgrade_db_instance: add retry; resource/alicloud_rds_db_proxy: add retry and fix bug. ([#6272](https://github.com/aliyun/terraform-provider-alicloud/issues/6272))
- resource/alicloud_db_backup_policy: add retry; resource/alicloud_db_connection: add retry; resource/alicloud_db_readonly_instance: add retry and added the field effective_time. ([#6273](https://github.com/aliyun/terraform-provider-alicloud/issues/6273))
- resource/alicloud_rds_instance_cross_backup_policy: add retry and fix bug; resource/alicloud_rds_parameter_group: add retry; resource/alicloud_rds_service_linked_role: add retry. ([#6276](https://github.com/aliyun/terraform-provider-alicloud/issues/6276))
- resource/alicloud_ess_scaling_configuration: fixes the ServiceUnavailable error when updating the data_disk. ([#6290](https://github.com/aliyun/terraform-provider-alicloud/issues/6290))
- resource/alicloud_lindorm_instance: fixes the panic error caused by no setting instance_storage. ([#6292](https://github.com/aliyun/terraform-provider-alicloud/issues/6292))
- resource/alicloud_redis_tair_instance: Improves shard_count modify api; testcases: Fix resource/alicloud_redis_tair_instance; Improves the docs shard_count. ([#6296](https://github.com/aliyun/terraform-provider-alicloud/issues/6296))
- resource/alicloud_ddoscoo_domain_resource: Added the field cname. ([#6298](https://github.com/aliyun/terraform-provider-alicloud/issues/6298))
- docs: Improves the cen docs example. ([#6258](https://github.com/aliyun/terraform-provider-alicloud/issues/6258))
- docs: Improves the kafka docs example. ([#6284](https://github.com/aliyun/terraform-provider-alicloud/issues/6284))
- docs: corrects available version number for the new attributes. ([#6285](https://github.com/aliyun/terraform-provider-alicloud/issues/6285))
- docs: Improves the amqp docs example. ([#6288](https://github.com/aliyun/terraform-provider-alicloud/issues/6288))
- docs: alicloud_alb_server_group health_check_protocol description fixed. ([#6297](https://github.com/aliyun/terraform-provider-alicloud/issues/6297))

## 1.207.1 (July 01, 2023)

ENHANCEMENTS:

- provider: assume_role supports setting external_id; resource/alicloud_alikafka_instance: Fixes the attribute topic_quota diff and update error; resource/alicloud_ess_scaling_configuration: Fixes the setting instance_pattern_infos failed error ([#6277](https://github.com/aliyun/terraform-provider-alicloud/issues/6277))
- resource/alicloud_lindorm_instance: Enlarges the cold_storage max value to 1000000 ([#6283](https://github.com/aliyun/terraform-provider-alicloud/issues/6283))
- resource/alicloud_rds_db_instance_endpoint: add retry; resource/alicloud_rds_db_instance_endpoint_address: add retry; resource/alicloud_rds_db_node: add retry. ([#6275](https://github.com/aliyun/terraform-provider-alicloud/issues/6275))
- resource/alicloud_ocean_base_instance: modify attribute instance_class supports more specification. ([#6270](https://github.com/aliyun/terraform-provider-alicloud/issues/6270))
- resource/alicloud_ga_basic_accelerator: Added the field tags ([#6260](https://github.com/aliyun/terraform-provider-alicloud/issues/6260))
- resource/alicloud_ga_acl: Added the field tags ([#6259](https://github.com/aliyun/terraform-provider-alicloud/issues/6259))
- resource/alicloud_ga_bandwidth_package: Added the field tags ([#6257](https://github.com/aliyun/terraform-provider-alicloud/issues/6257))
- resource/alicloud_sae_namespace: Improved resource retry strategy ([#6253](https://github.com/aliyun/terraform-provider-alicloud/issues/6253))
- resource/alicloud_ga_endpoint_group: Added the field enable_proxy_protocol and tags ([#6250](https://github.com/aliyun/terraform-provider-alicloud/issues/6250))
- resource/alicloud_ga_accelerator: Added the field tags ([#6249](https://github.com/aliyun/terraform-provider-alicloud/issues/6249))
- data-source/alicloud_rds_slots: add retry;resource/alicloud_db_instance: add retry;resource/alicloud_rds_ddr_instance: add retry. ([#6263](https://github.com/aliyun/terraform-provider-alicloud/issues/6263))
- docs: Improves the dns docs example ([#6282](https://github.com/aliyun/terraform-provider-alicloud/issues/6282))
- docs: Improves the alb docs example ([#6279](https://github.com/aliyun/terraform-provider-alicloud/issues/6279))
- docs: Improves the adb docs example ([#6274](https://github.com/aliyun/terraform-provider-alicloud/issues/6274))
- docs: Improves the cen docs example ([#6252](https://github.com/aliyun/terraform-provider-alicloud/issues/6252))
- Update Readme ([#6278](https://github.com/aliyun/terraform-provider-alicloud/issues/6278))

## 1.207.0 (June 20, 2023)

- **New Resource:** `alicloud_eip_segment_address` ([#6225](https://github.com/aliyun/terraform-provider-alicloud/issues/6225))

ENHANCEMENTS:

- resource/alicloud_adb_db_cluster: Added the field elastic_io_resource_size and disk_performance_level. ([#6116](https://github.com/aliyun/terraform-provider-alicloud/issues/6116))
- resource/alicloud_polardb_backup_policy: polardb support backup policy. ([#6147](https://github.com/aliyun/terraform-provider-alicloud/issues/6147))
- resource/alicloud_ga_ip_set: Added the field isp_type. ([#6171](https://github.com/aliyun/terraform-provider-alicloud/issues/6171))
- resource/alicloud_common_bandwidth_package: add new attibutes tags, create_time. ([#6187](https://github.com/aliyun/terraform-provider-alicloud/issues/6187))
- resource/alicloud_vpc_public_ip_address_pool_cidr_block: add new attribute create_time;resource/alicloud_vpc_dhcp_options_set: add new attributes ipv6_lease_time, lease_time, tags, resource_group_id;resource/alicloud_vpc_peer_connection: adds new attributes tags, resource_group_id;resource/alicloud_vpc_ipv6_internet_bandwidth: optimize validateFunc implementation. ([#6188](https://github.com/aliyun/terraform-provider-alicloud/issues/6188))
- resource/alicloud_rds_clone_db_instance: Adds new attribute zone_id_slave_a and zone_id_slave_b to support creating MySQL Cluster Edition. ([#6201](https://github.com/aliyun/terraform-provider-alicloud/issues/6201))
- resource/alicloud_cms_site_monitor: Supported interval set to 30, 60. ([#6217](https://github.com/aliyun/terraform-provider-alicloud/issues/6217))
- resource/alicloud_kms_key: Added the field tags. ([#6222](https://github.com/aliyun/terraform-provider-alicloud/issues/6222))
- resource/alicloud_eip_address: add new attributes zone,pricing_cycle; data-source/alicloud_eip_addresses: modify the parameter mapping function. ([#6225](https://github.com/aliyun/terraform-provider-alicloud/issues/6225))
- resource/alicloud_ga_listener: Added the field forwarded_for_config. ([#6227](https://github.com/aliyun/terraform-provider-alicloud/issues/6227))
- resource/alicloud_ga_forwarding_rule: Added the field rule_action_value. ([#6228](https://github.com/aliyun/terraform-provider-alicloud/issues/6228))
- resource/alicloud_rds_clone_db_instance: Support for cloning serverless instances. ([#6231](https://github.com/aliyun/terraform-provider-alicloud/issues/6231))
- resource/alicloud_lindorm_instance: Supported disk_category set to cloud_essd_pl0. ([#6232](https://github.com/aliyun/terraform-provider-alicloud/issues/6232))
- resource/alicloud_sae_ingress: Added the field cert_ids, load_balance_type, listener_protocol, rewrite_path and backend_protocol. ([#6236](https://github.com/aliyun/terraform-provider-alicloud/issues/6236))
- resource/alicloud_vpc_peer_connection: Fixes the ResourceNotFound.InstanceId error when destroying it. ([#6242](https://github.com/aliyun/terraform-provider-alicloud/issues/6242))
- resource/alicloud_common_bandwidth_package: Reset the default value to PayByTraffic. ([#6243](https://github.com/aliyun/terraform-provider-alicloud/issues/6243))
- resource/alicloud_eip_address: Improves the setting bandwidth value after applying it. ([#6244](https://github.com/aliyun/terraform-provider-alicloud/issues/6244))
- resource/alicloud_log_project: Ignores the system tag which starting with acs for the attribute tags. ([#6245](https://github.com/aliyun/terraform-provider-alicloud/issues/6245))
- resource/alicloud_resource_manager_account: Fixes the ConcurrentCallNotSupported error when creating it. ([#6246](https://github.com/aliyun/terraform-provider-alicloud/issues/6246))
- docs: Improves the sls docs example. ([#6210](https://github.com/aliyun/terraform-provider-alicloud/issues/6210))
- docs: Improves the hbr docs example. ([#6214](https://github.com/aliyun/terraform-provider-alicloud/issues/6214))
- docs: Improves the product Quota resources docs content. ([#6224](https://github.com/aliyun/terraform-provider-alicloud/issues/6224))
- docs: Improves the ga docs example. ([#6226](https://github.com/aliyun/terraform-provider-alicloud/issues/6226))
- docs: Improves the fc docs example. ([#6229](https://github.com/aliyun/terraform-provider-alicloud/issues/6229))
- docs: Improves the ess docs example. ([#6230](https://github.com/aliyun/terraform-provider-alicloud/issues/6230))
- docs: Improves the ecd docs example. ([#6233](https://github.com/aliyun/terraform-provider-alicloud/issues/6233))
- docs: Improves the mongodb docs example. ([#6234](https://github.com/aliyun/terraform-provider-alicloud/issues/6234))
- docs: Improves the dts docs example. ([#6238](https://github.com/aliyun/terraform-provider-alicloud/issues/6238))
- docs: Improves the resource alicloud_config_delivery example. ([#6247](https://github.com/aliyun/terraform-provider-alicloud/issues/6247))

## 1.206.0 (June 02, 2023)

- **New Resource:** `alicloud_redis_tair_instance` ([#6178](https://github.com/aliyun/terraform-provider-alicloud/issues/6178))
- **New Resource:** `alicloud_quotas_template_quota` ([#6183](https://github.com/aliyun/terraform-provider-alicloud/issues/6183))

ENHANCEMENTS:

- resource/alicloud_vpc: Adds new attribute classic_link_enabled, create_time, ipv6_cidr_blocks, ipv6_isp; resource/alicloud_vswitch: Adds new attributes create_time, resource_group_id, route_table_id. ([#6119](https://github.com/aliyun/terraform-provider-alicloud/issues/6119))
- resource/alicloud_db_instance : Supports for serverless instance creation. ([#6155](https://github.com/aliyun/terraform-provider-alicloud/issues/6155))
- resource/alicloud_vpc_prefix_list: Remove attribute Entries. ([#6168](https://github.com/aliyun/terraform-provider-alicloud/issues/6168))
- resource/alicloud_cen_bandwidth_package_attachment: Added retry stragety for error code InvalidOperation.CenBandwidthLimitsNotZero. ([#6169](https://github.com/aliyun/terraform-provider-alicloud/issues/6169))
- resource/alicloud_rds_db_instance_endpoint_address:fix the DescribeDBInstanceEndpoints interface error code. ([#6170](https://github.com/aliyun/terraform-provider-alicloud/issues/6170))
- resource/alicloud_ddoscoo_domain_resource: Removed the ForceNew for field proxy_types and rs_type, supports modifying them online. ([#6173](https://github.com/aliyun/terraform-provider-alicloud/issues/6173))
- provider: Adds trace id for the provider and it can be used to debug the request. ([#6174](https://github.com/aliyun/terraform-provider-alicloud/issues/6174))
- docs/alicloud_db_account : Supplement the explanation that the SQLServer engine does not support create high privilege account. ([#6175](https://github.com/aliyun/terraform-provider-alicloud/issues/6175))
- resource/alicloud_cdn_domain: adds new attributes: check_url, certificate_config.cert_id, certificate_config.cert_region, remove attribute certificate_config.force_set. ([#6176](https://github.com/aliyun/terraform-provider-alicloud/issues/6176))
- resource/alicloud_quotas_quota_application: adds new attributes env_language, create_time, effective_time; resource/alicloud_quotas_quota_alarm: adds new attributes: create_time, threshold_type. ([#6183](https://github.com/aliyun/terraform-provider-alicloud/issues/6183))
- resource/alicloud_route_table: add new attribute create_time; resource/alicloud_network_acl add new attribute tags, create_time; resource/alicloud_vpc_gateway_route_table_attachment: add new attribute create_time; resource/alicloud_vpc_ipv6_egress_rule: optimized validation implementation; resource/alicloud_vpc_traffic_mirror_filter: adds new attributes egress_rules, ingress_rules, resource_group_id, tags; resource/alicloud_vpc_traffic_mirror_session: adds new attributes resource_group_id, tags. ([#6186](https://github.com/aliyun/terraform-provider-alicloud/issues/6186))
- resource/alicloud_nlb_load_balancer: Added the field deletion_protection_enabled, deletion_protection_reason, modification_protection_status and modification_protection_reason. ([#6189](https://github.com/aliyun/terraform-provider-alicloud/issues/6189))
- resource/alicloud_rds_account: Improves the pending time when waiting for the instance is running after creating the account. ([#6190](https://github.com/aliyun/terraform-provider-alicloud/issues/6190))
- resource/alicloud_alb_load_balancer: Added the limit of the field tags. ([#6191](https://github.com/aliyun/terraform-provider-alicloud/issues/6191))
- Improves the docs example. ([#6192](https://github.com/aliyun/terraform-provider-alicloud/issues/6192))
- Improves the docs example. ([#6193](https://github.com/aliyun/terraform-provider-alicloud/issues/6193))
- Improves the docs example. ([#6194](https://github.com/aliyun/terraform-provider-alicloud/issues/6194))
- resource/alicloud_log_store: Enlarges the max_split_shard_count max valid value to 256. ([#6197](https://github.com/aliyun/terraform-provider-alicloud/issues/6197))
- Improves the docs example. ([#6199](https://github.com/aliyun/terraform-provider-alicloud/issues/6199))
- Improves the docs example. ([#6200](https://github.com/aliyun/terraform-provider-alicloud/issues/6200))
- resource/alicloud_sae_namespace: Added the field namespace_short_id and enable_micro_registration. ([#6202](https://github.com/aliyun/terraform-provider-alicloud/issues/6202))
- docs: Improves the docs of ga_acl and ga_acl_entry_attachment. ([#6203](https://github.com/aliyun/terraform-provider-alicloud/issues/6203))
- resource/alicloud_sae_application_scaling_rule: Added the field slb_id, slb_project, slb_log_store and vport; Supported metric_type set to QPS, RT, INTRANET_SLB_QPS, INTRANET_SLB_RT. ([#6204](https://github.com/aliyun/terraform-provider-alicloud/issues/6204))
- Improves the docs example. ([#6205](https://github.com/aliyun/terraform-provider-alicloud/issues/6205))
- resource/alicloud_redis_tair_instance: Improves default creation and update timeout; testcases: Fix resource/alicloud_redis_tair_instance; Improves the docs kvstore_zones. ([#6206](https://github.com/aliyun/terraform-provider-alicloud/issues/6206))

BUG FIXES:

- resource/alicloud_db_instance : fixed issue with instance status check timeout when creating PostgreSQL and modifying parameters, changing timeout from 500 to 1000. ([#6181](https://github.com/aliyun/terraform-provider-alicloud/issues/6181))
- resource/alicloud_ga_listener: Fixed proxy_protocol invalid error. ([#6184](https://github.com/aliyun/terraform-provider-alicloud/issues/6184))

## 1.205.0 (May 21, 2023)

- **New Resource:** `alicloud_compute_nest_service_instance` ([#6162](https://github.com/aliyun/terraform-provider-alicloud/issues/6162))
- **New Resource:** `alicloud_vpc_ha_vip` ([#6129](https://github.com/aliyun/terraform-provider-alicloud/issues/6129))
- **New Resource:** `alicloud_vpc_vswitch_cidr_reservation` ([#6130](https://github.com/aliyun/terraform-provider-alicloud/issues/6130))
- **New Data Source:** `alicloud_compute_nest_service_instances` ([#6162](https://github.com/aliyun/terraform-provider-alicloud/issues/6162))

ENHANCEMENTS:

- resource/alicloud_vpc_prefix_list: Adds new attribute ResourceGroupId, Tags etc. ([#6128](https://github.com/aliyun/terraform-provider-alicloud/issues/6128))
- resource/alicloud_ga_accelerator: Added the field bandwidth_billing_type. ([#6145](https://github.com/aliyun/terraform-provider-alicloud/issues/6145))
- datasource/alicloud_db_zones : Support serverless instance availability zone query. ([#6146](https://github.com/aliyun/terraform-provider-alicloud/issues/6146))
- datasource/alicloud_db_instance_classes : Support serverless instance specification query. ([#6148](https://github.com/aliyun/terraform-provider-alicloud/issues/6148))
- validation: Adds env variable TF_SKIP_RESOURCE_SCHEMA_VALIDATION to support skip resource attribute limitation. ([#6149](https://github.com/aliyun/terraform-provider-alicloud/issues/6149))
- resource/alicloud_alb_rule: Added the field cors_config and direction. ([#6150](https://github.com/aliyun/terraform-provider-alicloud/issues/6150))
- resource/alicloud_db_instance: Improves the limition for attribute validation. ([#6152](https://github.com/aliyun/terraform-provider-alicloud/issues/6152))
- resource/alicloud_polardb_cluster: Improves the limition for attribute validation. ([#6153](https://github.com/aliyun/terraform-provider-alicloud/issues/6153))
- resource/alicloud_mse_cluster: Added the field app_version. ([#6156](https://github.com/aliyun/terraform-provider-alicloud/issues/6156))
- resource/alicloud_forward_entry: Fixes the TaskConflict error when creating the resource. ([#6157](https://github.com/aliyun/terraform-provider-alicloud/issues/6157))
- datasource/alicloud_cen_transit_router_route_table_associations: Adds new attributes transit_router_attachment_id, transit_router_attachment_resource_id, and transit_router_attachment_resource_type. ([#6158](https://github.com/aliyun/terraform-provider-alicloud/issues/6158))
- resource/alicloud_gpdb_instance: Fixes the updating attribute ip_whitelist does not work bug. ([#6160](https://github.com/aliyun/terraform-provider-alicloud/issues/6160))
- resource/alicloud_vpc_flow_log: Adds new attribute AggregationInterval,ResourceGroupId,Tags,TrafficPath etc. ([#6161](https://github.com/aliyun/terraform-provider-alicloud/issues/6161))
- resource/alicloud_vpc_ipv4_gateway: Adds new attribute resource_group_id, tags, create_time, ipv4_gateway_id, ipv4_gateway_route_table_id. ([#6163](https://github.com/aliyun/terraform-provider-alicloud/issues/6163))
- resource/alicloud_vpc_ipv6_gateway: adds new attribute resource_group_id, tags, business_status, create_time, expired_time, instance_charge_type, ipv6_gateway_id; deprecated attribute spec. ([#6164](https://github.com/aliyun/terraform-provider-alicloud/issues/6164))

## 1.204.1 (May 12, 2023)

ENHANCEMENTS:

- docs: Improves the docs about available and deprecated version. ([#6112](https://github.com/aliyun/terraform-provider-alicloud/issues/6112))
- ci: Improves the ci trigger when a pr is approved. ([#6114](https://github.com/aliyun/terraform-provider-alicloud/issues/6114))
- resource/alicloud_rds_backup: Added retry strategy for error code BackupJobExists. ([#6117](https://github.com/aliyun/terraform-provider-alicloud/issues/6117))
- resource/alicloud_kms_secret: Added the field secret_type and extended_config. ([#6120](https://github.com/aliyun/terraform-provider-alicloud/issues/6120))
- docs/alicloud_config_rule: fix input_parameters description. ([#6123](https://github.com/aliyun/terraform-provider-alicloud/issues/6123))
- resource/alicloud_dcdn_domain: Added the field tags. ([#6124](https://github.com/aliyun/terraform-provider-alicloud/issues/6124))
- resource/alicloud_nlb_listener: Removes the limition for attribute security_policy_id and supports setting custom security policies. ([#6125](https://github.com/aliyun/terraform-provider-alicloud/issues/6125))
- resource/alicloud_ecs_disk_attachment: Setting the delay to 0 when waiting for the resource reaching target status. ([#6126](https://github.com/aliyun/terraform-provider-alicloud/issues/6126))
- resource/alicloud_ess_scaling_group:Update scalingGroup max_size min_size desired_capacity range [0-2000]. ([#6127](https://github.com/aliyun/terraform-provider-alicloud/issues/6127))
- docs/dcdn_domain_config: Improves the docs example. ([#6133](https://github.com/aliyun/terraform-provider-alicloud/issues/6133))
- resource/alicloud_vpc_public_ip_address_pool: Adds new attribute ResourceGroupId, Tags etc. ([#6134](https://github.com/aliyun/terraform-provider-alicloud/issues/6134))
- resource/alicloud_db_instance: Adds new attributes status and create_time; Fixes the connection string duplicate error caused by setting port to 3306 when creating. ([#6139](https://github.com/aliyun/terraform-provider-alicloud/issues/6139))
- resource/alicloud_polardb_cluster: Adds new attributes status and create_time. ([#6140](https://github.com/aliyun/terraform-provider-alicloud/issues/6140))
- resource/alicloud_cloud_firewall_instance: Attribute period supports setting 1 and 3. ([#6142](https://github.com/aliyun/terraform-provider-alicloud/issues/6142))

BUG FIXES:

- data source/alicloud_instance_types: Fixed the read error caused by filter bug. ([#6132](https://github.com/aliyun/terraform-provider-alicloud/issues/6132))
- resource/alicloud_pvtz_zone_record: Fixes the panic error when record id value out of range. ([#6138](https://github.com/aliyun/terraform-provider-alicloud/issues/6138))

## 1.204.0 (April 28, 2023)

- **New Resource:** `resource_alicloud_config_remediation` ([#6100](https://github.com/aliyun/terraform-provider-alicloud/issues/6100))
- **New Resource:** `alicloud_rds_db_instance_endpoint_address` ([#6090](https://github.com/aliyun/terraform-provider-alicloud/issues/6090))
- **New Resource:** `alicloud_tag_policy_attachment` ([#6071](https://github.com/aliyun/terraform-provider-alicloud/issues/6071))
- **New Resource:** `alicloud_eflo_subnet` ([#6019](https://github.com/aliyun/terraform-provider-alicloud/issues/6019))
- **New Resource:** `alicloud_service_catalog_portfolio` ([#6002](https://github.com/aliyun/terraform-provider-alicloud/issues/6002))
- **New Resource:** `alicloud_arms_remote_write` ([#5998](https://github.com/aliyun/terraform-provider-alicloud/issues/5998))
- **New Data Source:** `alicloud_rds_slots` ([#6075](https://github.com/aliyun/terraform-provider-alicloud/issues/6075))
- **New Data Source:** `alicloud_eflo_subnets` ([#6019](https://github.com/aliyun/terraform-provider-alicloud/issues/6019))
- **New Data Source:** `alicloud_service_catalog_portfolios` ([#6002](https://github.com/aliyun/terraform-provider-alicloud/issues/6002))
- **New Data Source:** `alicloud_arms_remote_writes` ([#5998](https://github.com/aliyun/terraform-provider-alicloud/issues/5998))

ENHANCEMENTS:

- resource/alicloud_resource_manager_resource_group: Added retry strategy for error code DeleteConflict.ResourceGroup.Resource. ([#6109](https://github.com/aliyun/terraform-provider-alicloud/issues/6109))
- resource/alicloud_cen_transit_router: Added retry strategy for error code IncorrectStatus.CenInstance. ([#6108](https://github.com/aliyun/terraform-provider-alicloud/issues/6108))
- resource/alicloud_cen_transit_router_vpc_attachment: Added the field auto_publish_route_enabled. ([#6106](https://github.com/aliyun/terraform-provider-alicloud/issues/6106))
- resource/alicloud_kvstore_instance: Engine version supports 7.0; Adds new attribute effective_time. ([#6104](https://github.com/aliyun/terraform-provider-alicloud/issues/6104))
- ci: Supports to checking the test file. ([#6102](https://github.com/aliyun/terraform-provider-alicloud/issues/6102))
- resource/alicloud_ecs_disk: Improves the deleting disk when it is PrePaid and setting DeleteWithInstance. ([#6099](https://github.com/aliyun/terraform-provider-alicloud/issues/6099))
- resource/alicloud_polardb_cluster: polardb support cluster serverless ([#6098](https://github.com/aliyun/terraform-provider-alicloud/issues/6098))
- resource/alicloud_emrv2_cluster: supported emr cluster data disk encrypted. ([#6097](https://github.com/aliyun/terraform-provider-alicloud/issues/6097))
- ci: Improves the ci and cd feature. ([#6096](https://github.com/aliyun/terraform-provider-alicloud/issues/6096))
- resource/alicloud_config_rule: Adds new attribute compliance,config_rule_arn,event_source etc. ([#6095](https://github.com/aliyun/terraform-provider-alicloud/issues/6095))
- resource/alicloud_cs_kubernetes_addon: Optimize component lifecycle management. ([#6091](https://github.com/aliyun/terraform-provider-alicloud/issues/6091))
- resource/alicloud_tag_policy: Added user_type compute and test fault tolerance. ([#6086](https://github.com/aliyun/terraform-provider-alicloud/issues/6086))
- resource/alicloud_oos_template: Removed the filed content validate limit; Supported content set to yaml value. ([#6085](https://github.com/aliyun/terraform-provider-alicloud/issues/6085))
- ci: Improves the integration test. ([#6084](https://github.com/aliyun/terraform-provider-alicloud/issues/6084))
- Revert "resource/alicloud_oss_bucket_object: Remvoes the server_side_encrypt on argument default value.". ([#6082](https://github.com/aliyun/terraform-provider-alicloud/issues/6082))
- ci: Improves the integration using concourse ci. ([#6080](https://github.com/aliyun/terraform-provider-alicloud/issues/6080))
- resource/alicloud_db_database : character_set are not case sensitive. ([#6008](https://github.com/aliyun/terraform-provider-alicloud/issues/6008))
- resource/alicloud_cen_transit_router_vpc_attachment: Added retry strategy for error code. ([#5949](https://github.com/aliyun/terraform-provider-alicloud/issues/5949))
- datasource/alicloud_instances: Supports filter enable_details and sets its default to true. ([#6107](https://github.com/aliyun/terraform-provider-alicloud/issues/6107))

BUG FIXES:

- resource/alicloud_db_account_privilege : Fix SQLServer account privilege time out bug. ([#6101](https://github.com/aliyun/terraform-provider-alicloud/issues/6101))
- data/alicloud_oss_buckets: Fixed lifecycleRule.Expiration nil bug. ([#6092](https://github.com/aliyun/terraform-provider-alicloud/issues/6092))
- resource/alicloud_resource_manager_account: Fixed abandon_able_check_id invalid error. ([#6055](https://github.com/aliyun/terraform-provider-alicloud/issues/6055))

## 1.203.0 (April 14, 2023)

- **New Resource:** `alicloud_arms_prometheus` ([#5961](https://github.com/aliyun/terraform-provider-alicloud/issues/5961))
- **New Resource:** `alicloud_tag_policy` ([#6057](https://github.com/aliyun/terraform-provider-alicloud/issues/6057))
- **New Resource:** `alicloud_oos_default_patch_baseline` ([#6058](https://github.com/aliyun/terraform-provider-alicloud/issues/6058))
- **New Resource:** `alicloud_ocean_base_instance` ([#6069](https://github.com/aliyun/terraform-provider-alicloud/issues/6069))
- **New Resource:** `alicloud_rds_db_instance_endpoint` ([#6056](https://github.com/aliyun/terraform-provider-alicloud/issues/6056))
- **New Resource:** `alicloud_chatbot_publish_task` ([#6014](https://github.com/aliyun/terraform-provider-alicloud/issues/6014))
- **New Resource:** `alicloud_arms_integration_exporter` ([#5990](https://github.com/aliyun/terraform-provider-alicloud/issues/5990))
- **New Data Source:** `alicloud_arms_integration_exporters` ([#5990](https://github.com/aliyun/terraform-provider-alicloud/issues/5990))
- **New Data Source:** `alicloud_chatbot_agents` ([#6014](https://github.com/aliyun/terraform-provider-alicloud/issues/6014))
- **New Data Source:** `alicloud_arms_prometheis` ([#5961](https://github.com/aliyun/terraform-provider-alicloud/issues/5961))
- **New Data Source:** `alicloud_ocean_base_instances` ([#6069](https://github.com/aliyun/terraform-provider-alicloud/issues/6069))

ENHANCEMENTS:

- resource/alicloud_log_alert add attribute template_configuration. ([#6026](https://github.com/aliyun/terraform-provider-alicloud/issues/6026))
- resource/alicloud_oss_bucket: Support ColdArchive storage class. ([#6049](https://github.com/aliyun/terraform-provider-alicloud/issues/6049))
- docs/alicloud_sae_application: Improves the examples.  ([#6051](https://github.com/aliyun/terraform-provider-alicloud/issues/6051))
- resource/alicloud_security_group_rule: Changed the Create SDK to common api to fix the read error caused by ipv6_cidr_ip value. ([#5988](https://github.com/aliyun/terraform-provider-alicloud/issues/5988))
- resource/alicloud_cen_instance_attachment: Added retry stragety for error code IncorrectStatus.VpcRouteTable. ([#6005](https://github.com/aliyun/terraform-provider-alicloud/issues/6005))
- resource/alicloud_ga_endpoint_group: Added retry stragety for error code NotActive.Listener. ([#6004](https://github.com/aliyun/terraform-provider-alicloud/issues/6004))
- doc/index: Optimize endpoints attribute description. ([#6025](https://github.com/aliyun/terraform-provider-alicloud/issues/6025))
- ci: supoorts integration test checking. ([#6041](https://github.com/aliyun/terraform-provider-alicloud/issues/6041))
- docs/db_database, docs/db_instance, docs/db_instance_classes, docs/db_instance_engines, docs/db_instances, docs/db_zones, docs/rds_clone_db_instance, docs/rds_upgrade_db_instance : RDS PPAS engine offline. ([#6017](https://github.com/aliyun/terraform-provider-alicloud/issues/6017))
- ci: Improves the consistency checking. ([#6068](https://github.com/aliyun/terraform-provider-alicloud/issues/6068))
- test: Improves the sweeper test by adding sweepAll function. ([#6073](https://github.com/aliyun/terraform-provider-alicloud/issues/6073))
- ci: Improves the integration test by using pull_request_target. ([#6074](https://github.com/aliyun/terraform-provider-alicloud/issues/6074))
- testcase: Added the resource alicloud_tag_policy region limit. ([#6063](https://github.com/aliyun/terraform-provider-alicloud/issues/6063))
- resource/alicloud_polardb_cluster: polardb support cluster category SENormal. ([#6000](https://github.com/aliyun/terraform-provider-alicloud/issues/6000))
- resource/alicloud_eip_address: Supported isp set to ChinaTelecom, ChinaUnicom, ChinaMobile, ChinaTelecom_L2, ChinaUnicom_L2, ChinaMobile_L2, BGP_FinanceCloud. ([#6076](https://github.com/aliyun/terraform-provider-alicloud/issues/6076))
- resource/alicloud_common_bandwidth_package: Supported isp set to ChinaTelecom, ChinaUnicom, ChinaMobile, ChinaTelecom_L2, ChinaUnicom_L2, ChinaMobile_L2, BGP_FinanceCloud. ([#6078](https://github.com/aliyun/terraform-provider-alicloud/issues/6078))
- resource/alicloud_eip_association: Adds new attribute vpc_id. ([#6065](https://github.com/aliyun/terraform-provider-alicloud/issues/6065))
- datasource/alicloud_instances: Supports the new field instance_name. ([#6077](https://github.com/aliyun/terraform-provider-alicloud/issues/6077))
- resource/alicloud_mongodb_instance: Adds new attribute parameters. ([#6072](https://github.com/aliyun/terraform-provider-alicloud/issues/6072))

BUG FIXES:

- resource/alicloud_nas_access_rule: Fixes the Throttling.User error when reading the resource. ([#6043](https://github.com/aliyun/terraform-provider-alicloud/issues/6043))
- resource/fc_function_async_invoke_config: Fix maximum_retry_attempts cannot be set to 0. ([#6048](https://github.com/aliyun/terraform-provider-alicloud/issues/6048))
- resource/alicloud_mongodb_instance: Fixed ssl_action invalid error. ([#6010](https://github.com/aliyun/terraform-provider-alicloud/issues/6010))
- testcase: Removed the resource cen_transit_route_table_aggregation region limit. ([#6030](https://github.com/aliyun/terraform-provider-alicloud/issues/6030))
- data source/alicloud_ram_users: Fixed the read error caused by filter bug; data source/alicloud_ram_groups: Fixed the read error caused by filter bug. ([#6018](https://github.com/aliyun/terraform-provider-alicloud/issues/6018))
- resource/alicloud_route_entry: Fixed the parse error caused by destination_cidrblock value. ([#6045](https://github.com/aliyun/terraform-provider-alicloud/issues/6045))
- resource/alicloud_nlb_load_balancer_security_group_attachment: Fixed the panic error caused by index out of range. ([#6052](https://github.com/aliyun/terraform-provider-alicloud/issues/6052))
- resource/alicloud_bastionhost_instance: Fixes the bastion host not found error when using intrenational account.  ([#6059](https://github.com/aliyun/terraform-provider-alicloud/issues/6059))
- resource/alicloud_ram_policy: Fixes the nil pointer error when getting policy versions. ([#6064](https://github.com/aliyun/terraform-provider-alicloud/issues/6064))
- docs/alicloud_amqp_instance: Removes the note for no supporting international account. ([#6066](https://github.com/aliyun/terraform-provider-alicloud/issues/6066))
- resource/alicloud_alidns_instance: Fixes the NotApplicable error when operating the resource using international account. ([#6070](https://github.com/aliyun/terraform-provider-alicloud/issues/6070))

## 1.202.0 (March 31, 2023)

- **New Resource:** `alicloud_rds_db_node` ([#6022](https://github.com/aliyun/terraform-provider-alicloud/issues/6022))
- **New Resource:** `alicloud_dbfs_auto_snap_shot_policy` ([#6023](https://github.com/aliyun/terraform-provider-alicloud/issues/6023))
- **New Resource:** `alicloud_cen_transit_route_table_aggregation` ([#5748](https://github.com/aliyun/terraform-provider-alicloud/issues/5748))
- **New Data Source:** `alicloud_cen_transit_route_table_aggregations` ([#5748](https://github.com/aliyun/terraform-provider-alicloud/issues/5748))
- **New Data Source:** `alicloud_dbfs_auto_snap_shot_policies` ([#6023](https://github.com/aliyun/terraform-provider-alicloud/issues/6023))

ENHANCEMENTS:

- resource/alicloud_log_store change max ttl back to 3650 ([#6046](https://github.com/aliyun/terraform-provider-alicloud/issues/6046))
- resource/alicloud_ecs_disk_attachment: Shortens the pending time after creating ([#6042](https://github.com/aliyun/terraform-provider-alicloud/issues/6042))
- resource/alicloud_ecs_disk: Remvoes the waiting after creating ([#6042](https://github.com/aliyun/terraform-provider-alicloud/issues/6042))
- resource/alicloud_hbase_instance: Enlarges the cold_storage_size max value to 100000000 ([#6029](https://github.com/aliyun/terraform-provider-alicloud/issues/6029))
- resource/alicloud_log_store add attribute hot_ttl and mode ([#5923](https://github.com/aliyun/terraform-provider-alicloud/issues/5923))
- resource/alicloud_cen_instance_attachment: Added retry stragety for error code IncorrectStatus.VpcRouteTable ([#6005](https://github.com/aliyun/terraform-provider-alicloud/issues/6005))
- resource/alicloud_rds_account:Add Query Instance Status ([#6013](https://github.com/aliyun/terraform-provider-alicloud/issues/6013))
- resource/alicloud_ga_endpoint_group: Added retry stragety for error code NotActive.Listener ([#6004](https://github.com/aliyun/terraform-provider-alicloud/issues/6004))
- datasource/alicloud_vpn_connections: Supports new output enable_dpd and enable_nat_traversal ([#6020](https://github.com/aliyun/terraform-provider-alicloud/issues/6020))
- ci: Improves the workflows bug when checking the consistency ([#6031](https://github.com/aliyun/terraform-provider-alicloud/issues/6031))
- testcase: Improves the resource alicloud_hbase_instance testcases ([#6034](https://github.com/aliyun/terraform-provider-alicloud/issues/6034))
- testcase: Removed the resource cen_transit_route_table_aggregation region limit ([#6030](https://github.com/aliyun/terraform-provider-alicloud/issues/6030))
- Function Compute supports proxy ([#6038](https://github.com/aliyun/terraform-provider-alicloud/issues/6038))

BUG FIXES:

- resource/alicloud_route_entry: Fixed the parse error caused by destination_cidrblock value ([#6045](https://github.com/aliyun/terraform-provider-alicloud/issues/6045))
- resource/alicloud_mongodb_instance: Fixed ssl_action invalid error ([#6010](https://github.com/aliyun/terraform-provider-alicloud/issues/6010))
- resource/alicloud_security_group_rule: Changed the Create SDK to common api to fix the read error caused by ipv6_cidr_ip value ([#5988](https://github.com/aliyun/terraform-provider-alicloud/issues/5988))
- resource/alicloud_cloud_connect_network_grant: Fixed the panic error caused by cen_uid type ([#6011](https://github.com/aliyun/terraform-provider-alicloud/issues/6011))
- data source/alicloud_ram_users: Fixed the read error caused by filter bug ([#6018](https://github.com/aliyun/terraform-provider-alicloud/issues/6018))
- data source/alicloud_ram_groups: Fixed the read error caused by filter bug ([#6018](https://github.com/aliyun/terraform-provider-alicloud/issues/6018))

## 1.201.2 (March 17, 2023)

BUG FIXES:

- resource/alicloud_nlb_server_group_server_attachment: Add retry error code IncorrectStatus.serverGroup when deleting. ([#5996](https://github.com/aliyun/terraform-provider-alicloud/issues/5996))
- resource/alicloud_db_instance:Fix RDS configuration change error. ([#6001](https://github.com/aliyun/terraform-provider-alicloud/issues/6001))
- resource/alicloud_nlb_server_group: setting the attribute http_check_method to computed, Fix an error with empty http_check_method attribute. ([#6003](https://github.com/aliyun/terraform-provider-alicloud/issues/6003))
- resource/alicloud_ga_bandwidth_package: Added retry stragety for error code BindExist.BandwidthPackage. ([#6006](https://github.com/aliyun/terraform-provider-alicloud/issues/6006))
- docs/db_database, db_instance, db_instances, rds_clone_db_instance : Update documents. ([#6009](https://github.com/aliyun/terraform-provider-alicloud/issues/6009))

## 1.201.1 (March 15, 2023)

BUG FIXES:

- resource/alicloud_vswitch: Repair the panic caused by the ipv6_cidr_block_mask value. ([#5993](https://github.com/aliyun/terraform-provider-alicloud/issues/5993))
- resource/alicloud_emrv2_cluster: Fixes the emr paymentType subscription cluster ([#5978](https://github.com/aliyun/terraform-provider-alicloud/issues/5978))

## 1.201.0 (March 15, 2023)

- **New Resource:** `alicloud_dcdn_er` ([#5934](https://github.com/aliyun/terraform-provider-alicloud/issues/5934))
- **New Resource:** `alicloud_eflo_vpd` ([#5963](https://github.com/aliyun/terraform-provider-alicloud/issues/5963))
- **New Resource:** `alicloud_dcdn_waf_rule` ([#5969](https://github.com/aliyun/terraform-provider-alicloud/issues/5969))
- **New Resource:** `alicloud_actiontrail_global_events_storage_region` ([#5969](https://github.com/aliyun/terraform-provider-alicloud/issues/5969))
- **New Data Source:** `alicloud_actiontrail_global_events_storage_region` ([#5969](https://github.com/aliyun/terraform-provider-alicloud/issues/5969))
- **New Data Source:** `alicloud_dcdn_waf_rules` ([#5969](https://github.com/aliyun/terraform-provider-alicloud/issues/5969))
- **New Data Source:** `alicloud_eflo_vpds` ([#5963](https://github.com/aliyun/terraform-provider-alicloud/issues/5963))

ENHANCEMENTS:

- resource/alicloud_vswitch: Adds new attribute enable_ipv6,ipv6_cidr_block_mask,ipv6_cidr_block ([#5714](https://github.com/aliyun/terraform-provider-alicloud/issues/5714))
- resource/alicloud_havip_attachment: Adds new attribute instance_type ([#5951](https://github.com/aliyun/terraform-provider-alicloud/issues/5951))
- resource/alicloud_resource_manager_resource_directory: Support new attribute member_deletion_status. ([#5985](https://github.com/aliyun/terraform-provider-alicloud/issues/5985))
- resource/alicloud_cen_transit_router_route_table: Added the field tags ([#5982](https://github.com/aliyun/terraform-provider-alicloud/issues/5982))
- resource/alicloud_rds_account:Add error code ([#5979](https://github.com/aliyun/terraform-provider-alicloud/issues/5979))
- resource/alicloud_db_readonly_instance : Read-only instance adaptation pay as you go. ([#5936](https://github.com/aliyun/terraform-provider-alicloud/issues/5936))
- resource/alicloud_drds_instance: Adds new attribute mysql_version ([#5953](https://github.com/aliyun/terraform-provider-alicloud/issues/5953))
- resource/alicloud_instance: Support new attribute dedicated_host_id. ([#5968](https://github.com/aliyun/terraform-provider-alicloud/issues/5968))
- resource/alicloud_db_instance : Update Document. ([#5970](https://github.com/aliyun/terraform-provider-alicloud/issues/5970))
- resource/alicloud_polardb_endpoint: polardb support endpoint db_endpoint_description ([#5964](https://github.com/aliyun/terraform-provider-alicloud/issues/5964))
- resource/alicloud_oos_patch_baseline: Adds the new attribute enumeration value AlmaLinux ([#5959](https://github.com/aliyun/terraform-provider-alicloud/issues/5959))
- resource/alicloud_alikafka_instance: Support new attribute io_max_spec. ([#5966](https://github.com/aliyun/terraform-provider-alicloud/issues/5966))
- docs: Improves the docs example ([#5967](https://github.com/aliyun/terraform-provider-alicloud/issues/5967))
- docs/forward_entry: Improves the docs example ([#5972](https://github.com/aliyun/terraform-provider-alicloud/issues/5972))
- testcase/alicloud_db_readonly_instance : Repair of automation test failure in Germany region ([#5987](https://github.com/aliyun/terraform-provider-alicloud/issues/5987))

BUG FIXES:

- resource/alicloud_instance: Fixes the user data diff error when using base64 encoding ([#5989](https://github.com/aliyun/terraform-provider-alicloud/issues/5989))
- resource/alicloud_cms_site_monitor: Fix English lower case bug. ([#5984](https://github.com/aliyun/terraform-provider-alicloud/issues/5984))
- resource/alicloud_nlb_server_group_server_attachment: fix test case TestAccAlicloudNLBServerGroupServerAttachment_basic0. Add retry error code Conflict.Lock when creating. ([#5980](https://github.com/aliyun/terraform-provider-alicloud/issues/5980))
- resource/alicloud_kvstore_instance: Fixes the InstanceType.NotSupport error when running terraform plan; Fixes the setting auto_renew does not work bug ([#5976](https://github.com/aliyun/terraform-provider-alicloud/issues/5976))
- resource/alicloud_waf_certificate: Fix Test Cases. resource_alicloud_waf_domain: Fix Test Cases. ([#5971](https://github.com/aliyun/terraform-provider-alicloud/issues/5971))
- resource_alicloud_waf_certificate_test: Fix Test Cases. ([#5971](https://github.com/aliyun/terraform-provider-alicloud/issues/5971))
- resource/alicloud_vpc_traffic_mirror_filter: Fix the verification error of traffic_mirror_filter_description and traffic_mirror_filter_name attribute. ([#5958](https://github.com/aliyun/terraform-provider-alicloud/issues/5958))
- resource/alicloud_dms_enterprise_instance: fixed the data_link_name to Computed. ([#5958](https://github.com/aliyun/terraform-provider-alicloud/issues/5958))
- datasource/alicloud_vpc_traffic_mirror_filter_egress_rules: Fix paging query errors. ([#5958](https://github.com/aliyun/terraform-provider-alicloud/issues/5958))
- datasource/alicloud_vpc_traffic_mirror_filter_ingress_rules: Fix paging query errors. ([#5958](https://github.com/aliyun/terraform-provider-alicloud/issues/5958))
- data_source_alicloud_waf_domains: Fix Test Cases. ([#5971](https://github.com/aliyun/terraform-provider-alicloud/issues/5971))
- data_source_alicloud_waf_certificates: Fix Test Cases. ([#5971](https://github.com/aliyun/terraform-provider-alicloud/issues/5971))
- data_source_alicloud_waf_instances: Fix Test Cases. ([#5971](https://github.com/aliyun/terraform-provider-alicloud/issues/5971))


## 1.200.0 (March 03, 2023)

- **New Resource:** `alicloud_wafv3_instance` ([#5919](https://github.com/aliyun/terraform-provider-alicloud/issues/5919))
- **New Resource:** `alicloud_wafv3_domain` ([#5947](https://github.com/aliyun/terraform-provider-alicloud/issues/5947))
- **New Resource:** `alicloud_alb_load_balancer_common_bandwidth_package_attachment` ([#5937](https://github.com/aliyun/terraform-provider-alicloud/issues/5937))
- **New Data Source:** `alicloud_wafv3_domains` ([#5947](https://github.com/aliyun/terraform-provider-alicloud/issues/5947))
- **New Data Source:** `alicloud_wafv3_instances` ([#5919](https://github.com/aliyun/terraform-provider-alicloud/issues/5919))

ENHANCEMENTS:

- resource/alicloud_cms_alarm: Removeed the statistics enums limitation ([#5950](https://github.com/aliyun/terraform-provider-alicloud/issues/5950))
- resource/alicloud_common_bandwidth_package_attachment: Support new attribute cancel_common_bandwidth_package_ip_bandwidth ([#5952](https://github.com/aliyun/terraform-provider-alicloud/issues/5952))
- datasource/alicloud_db_instances : Add query instance detailed information by engine as MariaDB. datasource/alicloud_rds_character_set_names : Add query RDS character set names by engine as MariaDB. ([#5943](https://github.com/aliyun/terraform-provider-alicloud/issues/5943))
- resource/alicloud_db_instance : Create serverless instance and update serverlessConfig params. resource/alicloud_rds_clone_db_instance : Clone serverless instance and update serverlessConfig params. datasource/alicloud_db_zones : Query serverless zones. datasource/alicloud_db_instance_classes : Query serverless instance classes. ([#5911](https://github.com/aliyun/terraform-provider-alicloud/issues/5911))
- resource/alicloud_route_entry: Added retry stragety for error code ([#5939](https://github.com/aliyun/terraform-provider-alicloud/issues/5939))
- resource/alicloud_cen_transit_router_grant_attachment: Added retry stragety for error code ([#5948](https://github.com/aliyun/terraform-provider-alicloud/issues/5948))
- resource/alicloud_kvstore_instance: Adds new attribute tde_status,encryption_name,encryption_key,role_arn ([#5870](https://github.com/aliyun/terraform-provider-alicloud/issues/5870))
- resource/alicloud_vpc_ipv4_gateway: Added retry stragety for error code ([#5938](https://github.com/aliyun/terraform-provider-alicloud/issues/5938))
- resource/alicloud_instance: Support output attribute os_type, os_name, memory, primary_ip_address, cpu. ([#5933](https://github.com/aliyun/terraform-provider-alicloud/issues/5933))
- resource/alicloud_havip_attachment: Added the field force ([#5925](https://github.com/aliyun/terraform-provider-alicloud/issues/5925))
- resource/alicloud_eip_address: Adds new attribute log_project,log_store ([#5917](https://github.com/aliyun/terraform-provider-alicloud/issues/5917))
- resource/alicloud_rds_db_instance_endpoint_address:add engine PostgreSQL ([#5928](https://github.com/aliyun/terraform-provider-alicloud/issues/5928))
- resource/alicloud_ddosbgp_instance: Removed the ForceNew for field period ([#5926](https://github.com/aliyun/terraform-provider-alicloud/issues/5926))
- resource/alicloud_polardb_cluster: polardb support encryption with CMK ([#5924](https://github.com/aliyun/terraform-provider-alicloud/issues/5924))
- docs: Improves the docs example ([#5921](https://github.com/aliyun/terraform-provider-alicloud/issues/5921))
- docs: Improves the docs example and Improves the resource testcases ([#5935](https://github.com/aliyun/terraform-provider-alicloud/issues/5935))
- docs/mhub_app: Improves the docs example ([#5941](https://github.com/aliyun/terraform-provider-alicloud/issues/5941))
- testcase: Modify the ECS instance specifications to support new VPC features ([#5942](https://github.com/aliyun/terraform-provider-alicloud/issues/5942))

BUG FIXES:

- resource/alicloud_lindorm_instance: Fixes the upgrading core_single_storage does not work bug; Enlarges the update default timeout to 180 mins ([#5956](https://github.com/aliyun/terraform-provider-alicloud/issues/5956))
- resource/alicloud_express_connect_router_interface: Fix a bug where the read function filter was not working ([#5954](https://github.com/aliyun/terraform-provider-alicloud/issues/5954))
- resource/alicloud_db_readonly_instance: Fixes the nil pointer error ([#5955](https://github.com/aliyun/terraform-provider-alicloud/issues/5955))
- resource/alicloud_db_instance:Fix the conflict between opening expansion and storage ([#5931](https://github.com/aliyun/terraform-provider-alicloud/issues/5931))
- testcase: Fix test cases for cen. ([#5946](https://github.com/aliyun/terraform-provider-alicloud/issues/5946))

## Previous Releases

For information on prior major releases, see [v1.200.0 changelog](https://github.com/aliyun/terraform-provider-alicloud/blob/v1.200.0/CHANGELOG.md).
