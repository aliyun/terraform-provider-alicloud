package polardb_test

// The knowledge-base sweeper and the Go-side KnowledgeSpace prerequisite
// fixture live here. The prerequisite chain (the shared default VPC with one of its
// vswitches and a security group, an OSS bucket and the paid KnowledgeSpace with its
// auto-provisioned DBCluster) is resolved through public APIs before resource.Test so
// the HCL config can embed the returned space ID, and the deletable parts are torn
// down after the knowledge bases are destroyed.
//
// The network prerequisites are a shared VPC the fixture resolves per account: the
// "default-NODELETING" VPCs first, following the same convention as the DTS
// synchronization tests (see alicloud/service/dts/resource_synchronization_job_test.go),
// then the account default VPC or another shared VPC — the ACC runner and the
// HCL/CLI channels use different shared accounts, so the discovery cannot assume a
// particular VPC inventory. A per-run private VPC cannot work here:
// CreateKnowledgeSpace provisions a protected Reverse-type privatelink endpoint
// inside the given VPC, whose service-managed ENI cannot be released account-side
// (DeleteNetworkInterface answers InvalidOperation.EniServiceManaged and the
// endpoint itself is EndpointProtected), so DeleteSecurityGroup, DeleteVSwitch
// and DeleteVpc keep failing with DependencyViolation long after the cluster itself
// is gone. Sharing an existing VPC sidesteps both that undeletable chain and the
// account's frequently saturated cn-beijing VPC quota. The endpoint and its ENI stay
// behind as documented product-side residue until the PolarDB service reclaims them
// (observed within a few hours of cluster deletion), and the fixture never deletes
// anything it did not create.
//
// KnowledgeSpace itself has no delete API, so the fixture deletes the auto-provisioned
// DBCluster instead; the space record itself remains as a documented product-side
// residue. The fixture is shared and reference counted within one Go test process: tests
// running in the same process (for example one -run invocation selecting several test
// functions) reuse one space and one cluster. Separate processes, such as the ACC runner
// starting each test function in its own process, cannot share this in-process state and
// each create and release their own fixture.

import (
	"context"
	"fmt"
	"log"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/ecs"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/vpc"
	"github.com/aliyun/aliyun-oss-go-sdk/oss"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/acctest"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/connectivity"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/helper"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/service/polardb"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/sweep"
	sdkterraform "github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func init() {
	resource.AddTestSweepers("alicloud_polardb_knowledge_base", &resource.Sweeper{
		Name: "alicloud_polardb_knowledge_base",
		F:    testSweepPolarDBKnowledgeBases,
	})
}

// polarDBKnowledgeSpaceRegion is fixed for the whole fixture: the CreateKnowledgeSpace
// contract requires a region, and the shared default VPC, the space's OSS bucket and
// the auto-provisioned DBCluster must live in the same region. The zone is not fixed:
// it is read from the shared VPC's vswitch, which CreateKnowledgeSpace must match.
const polarDBKnowledgeSpaceRegion = "cn-beijing"

// polarDBKnowledgeSpaceFixture is the shared, process-local, reference-counted
// prerequisite. refs counts the tests in this process currently holding the fixture;
// the release that drops it to zero performs the teardown, so the DBCluster is billed
// only for the actual test run duration instead of once per test function in the same
// process. A separate process (the ACC runner starts one per test function) holds its
// own fixture and releases it at the end of its test.
type polarDBKnowledgeSpaceFixture struct {
	mu       sync.Mutex
	refs     int
	created  bool
	client   *connectivity.AliyunClient
	name     string
	bucket   string
	spaceId  string
	cluster  string
	testName string
}

var polarDBKnowledgeSpaceShared polarDBKnowledgeSpaceFixture

// knowledgeBaseExternalFixturesEnabled reports whether the KnowledgeSpace fixture may
// configure the provider and create cloud objects. plugin-testing checks TF_ACC only
// inside resource.Test, so every TestAcc function mirrors that gate before calling the
// fixture or any helper that configures the provider or touches the API.
func knowledgeBaseExternalFixturesEnabled() bool {
	return os.Getenv(resource.EnvTfAcc) != ""
}

// acquirePolarDBKnowledgeSpace returns the shared fixture, creating the prerequisite
// chain on first use. The matching release is registered through t.Cleanup, so a
// failure anywhere in the test still tears the chain down.
func acquirePolarDBKnowledgeSpace(t *testing.T) *polarDBKnowledgeSpaceFixture {
	t.Helper()
	f := &polarDBKnowledgeSpaceShared
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.created {
		f.create(t)
	}
	f.refs++
	t.Cleanup(func() { f.release(t) })
	return f
}

// create builds the prerequisite chain. Every failure is fatal on the first
// acquiring test: without the space the knowledge base cannot be created at all, so
// half-created chains are torn down immediately instead of leaking.
func (f *polarDBKnowledgeSpaceFixture) create(t *testing.T) {
	t.Helper()
	client := polarDBKnowledgeSpaceTestClient(t)
	f.client = client
	rand := tfacctest.RandIntRange(100000, 999999)
	f.name = fmt.Sprintf("tf-testAccPolarDBKB%d", rand)
	f.bucket = fmt.Sprintf("tf-testacc-pkb-%d", rand)
	f.testName = t.Name()

	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Minute)
	defer cancel()

	// The bucket and the space's DBCluster are the only created resources; every step
	// records what it created so release can skip what never got created.
	var cleanupChain []func(context.Context) error
	fail := func(step string, err error) {
		for i := len(cleanupChain) - 1; i >= 0; i-- {
			if cerr := cleanupChain[i](ctx); cerr != nil {
				t.Logf("rolling back the KnowledgeSpace prerequisite chain after failed %s: %v", step, cerr)
			}
		}
		t.Fatalf("creating the KnowledgeSpace prerequisite %s: %v", step, err)
	}

	// 1. Shared default VPC network. Nothing is created here, so there is nothing to
	// roll back; a missing shared network is a fixture precondition failure.
	vpcId, vswId, zoneId, sgId, err := polarDBKnowledgeSpaceDefaultNetwork(client)
	if err != nil {
		t.Fatalf("resolving the shared default network for the KnowledgeSpace fixture: %v", err)
	}
	log.Printf("[INFO] fixture %s: using shared default VPC %s, VSwitch %s (zone %s) and security group %s", f.name, vpcId, vswId, zoneId, sgId)

	// 2. OSS bucket. CreateKnowledgeSpace reads the embedding source from this bucket,
	// and OSSAccessKey/OSSSecretKey must be durable keys with OSS permissions.
	if err := polarDBKnowledgeSpaceCreateBucket(client, f.bucket); err != nil {
		fail("OSS bucket", err)
	}
	cleanupChain = append(cleanupChain, func(ctx context.Context) error {
		return polarDBKnowledgeSpaceDeleteBucket(client, f.bucket)
	})

	// 3. KnowledgeSpace itself.
	spaceId, clusterId, err := polarDBKnowledgeSpaceCreateSpace(ctx, client, f.name, f.bucket, vpcId, vswId, zoneId, sgId)
	if err != nil {
		fail("KnowledgeSpace", err)
	}
	f.spaceId = spaceId
	f.cluster = clusterId
	// The DBCluster is released by release(), not by this chain: it must only be deleted
	// after every remaining knowledge base of the space is gone.
	cleanupChain = append(cleanupChain, func(ctx context.Context) error {
		return polarDBKnowledgeSpaceDeleteCluster(ctx, client, clusterId)
	})

	if err := polarDBKnowledgeSpaceWaitActivation(ctx, client, spaceId); err != nil {
		fail("KnowledgeSpace activation wait", err)
	}
	f.created = true
}

// release drops one reference; the release that reaches zero tears down what the
// fixture created, in reverse order. The shared network is not touched. Teardown
// failures are reported on the releasing test so they surface in the ACC log instead
// of silently leaking a paid cluster.
func (f *polarDBKnowledgeSpaceFixture) release(t *testing.T) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refs--
	if f.refs > 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Minute)
	defer cancel()

	// 1. Knowledge bases the Terraform destroy step did not remove (a failed or skipped
	// step leaves them behind). DeleteKnowledgeSpace prerequisites first: the cluster
	// cannot be released while knowledge bases still reference the space.
	if err := polarDBKnowledgeSpaceDeleteRemainingBases(ctx, f.client, f.spaceId); err != nil {
		t.Errorf("deleting the remaining knowledge bases of space %s: %v", f.spaceId, err)
	}

	// 2. The auto-provisioned DBCluster. There is no DeleteKnowledgeSpace API, so
	// deleting the cluster is the only way to stop its billing. The space record, the
	// protected privatelink endpoint and its service-managed ENI remain in the shared
	// VPC as documented product-side residue; the PolarDB service reclaims the endpoint
	// on its own schedule, and the fixture cannot and must not delete the shared
	// network around it.
	if err := polarDBKnowledgeSpaceDeleteCluster(ctx, f.client, f.cluster); err != nil {
		t.Errorf("deleting the KnowledgeSpace DBCluster %s: %v", f.cluster, err)
	}

	// 3. Storage prerequisite.
	if f.bucket != "" {
		if err := polarDBKnowledgeSpaceDeleteBucket(f.client, f.bucket); err != nil {
			t.Errorf("deleting the OSS bucket %s: %v", f.bucket, err)
		}
	}
	log.Printf("[INFO] PolarDB KnowledgeSpace fixture %s (%s) released", f.name, f.testName)
}

// polarDBKnowledgeSpaceTestClient returns the shared provider's client, configuring
// the provider from the environment first if no earlier test has done so. PreCheck
// runs before any Terraform command, so Meta() can still be nil at fixture time.
func polarDBKnowledgeSpaceTestClient(t *testing.T) *connectivity.AliyunClient {
	t.Helper()
	if meta := acctest.Provider.Meta(); meta != nil {
		return meta.(*connectivity.AliyunClient)
	}
	raw := sdkterraform.NewResourceConfigRaw(map[string]interface{}{"region": polarDBKnowledgeSpaceRegion})
	if diagnostics := acctest.Provider.Configure(context.Background(), raw); diagnostics.HasError() {
		t.Fatalf("configuring the provider for the KnowledgeSpace fixture: %v", diagnostics)
	}
	return acctest.Provider.Meta().(*connectivity.AliyunClient)
}

// polarDBKnowledgeSpaceDefaultNetwork resolves the shared network prerequisites: the
// first available VPC named "default-NODELETING" that has an available vswitch and a
// security group, plus that vswitch (with its zone, which CreateKnowledgeSpace must
// match) and a security group. See the package comment for why the fixture shares
// this VPC instead of creating a private network.
//
// The discovery must not assume a particular account inventory: the ACC runner and
// the HCL/CLI channels turned out to use different shared accounts, and the account
// the ACC tests run on has no VPC named "default-NODELETING" at all (its unfiltered
// DescribeVpcs returns a handful of VPCs while the other account holds the shared
// NODELETING ones). The scan therefore pages over the unfiltered DescribeVpcs
// result client side — the same convention the alicloud_vpcs data source uses for
// name_regex — and probes candidates in preference order: the shared NODELETING
// VPCs (the dts fixture convention this grew out of), then the account default
// VPC, then other shared VPCs, with test-prefixed ones last. The network list
// calls go through the typed SDK requests (client.VpcSdkRpc / client.EcsSdkRpc),
// the same delivery the production VPC and ECS readers use; every candidate is
// validated client side, and the failure message reports the unfiltered scan
// count, the server TotalCount and per-candidate rejection reasons, which makes
// any future discovery failure self-explaining.
func polarDBKnowledgeSpaceDefaultNetwork(client *connectivity.AliyunClient) (string, string, string, string, error) {
	const (
		vpcName    = "default-NODELETING"
		probeLimit = 40
	)
	var (
		scanned    int
		totalCount int
		candidates []polarDBKnowledgeSpaceVpc
	)
	for page := 1; page <= 50; page++ {
		request := vpc.CreateDescribeVpcsRequest()
		request.RegionId = polarDBKnowledgeSpaceRegion
		request.PageSize = requests.NewInteger(50)
		request.PageNumber = requests.NewInteger(page)
		response, err := polarDBKnowledgeSpaceDescribeVpcs(client, request)
		if err != nil {
			return "", "", "", "", err
		}
		items := response.Vpcs.Vpc
		scanned += len(items)
		totalCount = response.TotalCount
		for _, object := range items {
			if object.VpcId == "" || object.Status != "Available" {
				continue
			}
			candidates = append(candidates, polarDBKnowledgeSpaceVpc{
				id:        object.VpcId,
				name:      object.VpcName,
				isDefault: object.IsDefault,
			})
		}
		if polarDBKnowledgeSpaceScanDone(len(items), page, response.TotalCount, response.PageSize) {
			break
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		return polarDBKnowledgeSpaceVpcRank(candidates[i], vpcName) < polarDBKnowledgeSpaceVpcRank(candidates[j], vpcName)
	})
	var reasons []string
	probed := 0
	for _, candidate := range candidates {
		if probed >= probeLimit {
			break
		}
		probed++
		vswId, zoneId, err := polarDBKnowledgeSpaceFindVSwitch(client, candidate.id)
		if err != nil {
			return "", "", "", "", err
		}
		if vswId == "" {
			reasons = append(reasons, fmt.Sprintf("%s (%s): no available vswitch", candidate.id, candidate.name))
			continue
		}
		sgId, err := polarDBKnowledgeSpaceFindSecurityGroup(client, candidate.id)
		if err != nil {
			return "", "", "", "", err
		}
		if sgId == "" {
			reasons = append(reasons, fmt.Sprintf("%s (%s): no user-managed security group", candidate.id, candidate.name))
			continue
		}
		return candidate.id, vswId, zoneId, sgId, nil
	}
	return "", "", "", "", fmt.Errorf("DescribeVpcs scanned %d VPCs (server TotalCount %d, %d available, probed %d) and found no usable shared network in %s: %s", scanned, totalCount, len(candidates), probed, polarDBKnowledgeSpaceRegion, strings.Join(reasons, "; "))
}

// polarDBKnowledgeSpaceVpc is one VPC candidate of the fixture network discovery.
type polarDBKnowledgeSpaceVpc struct {
	id        string
	name      string
	isDefault bool
}

// polarDBKnowledgeSpaceVpcRank orders the discovery candidates: the shared
// NODELETING VPCs first, then the account default VPC, then other shared VPCs,
// and VPCs whose name carries the test prefixes last because they are likely
// owned by another running test.
func polarDBKnowledgeSpaceVpcRank(candidate polarDBKnowledgeSpaceVpc, vpcName string) int {
	switch {
	case candidate.name == vpcName:
		return 0
	case candidate.isDefault:
		return 1
	case polarDBKnowledgeSpaceLooksLikeTestName(candidate.name):
		return 3
	default:
		return 2
	}
}

// polarDBKnowledgeSpaceLooksLikeTestName reports whether a resource name carries
// the conventional test prefixes, marking it as another test's sweepable debris.
func polarDBKnowledgeSpaceLooksLikeTestName(name string) bool {
	name = strings.ToLower(name)
	return strings.HasPrefix(name, "tf-test") || strings.HasPrefix(name, "tf_test")
}

// polarDBKnowledgeSpaceDescribeVpcs runs one DescribeVpcs request through the typed
// SDK path with the shared retry catcher used by the production VPC readers.
func polarDBKnowledgeSpaceDescribeVpcs(client *connectivity.AliyunClient, request *vpc.DescribeVpcsRequest) (*vpc.DescribeVpcsResponse, error) {
	var response *vpc.DescribeVpcsResponse
	invoker := helper.NewInvoker()
	err := invoker.Run(func() error {
		raw, err := client.VpcSdkRpc(request, vpc.CreateDescribeVpcsResponse())
		if err != nil {
			return fmt.Errorf("calling DescribeVpcs: %w", err)
		}
		response, _ = raw.(*vpc.DescribeVpcsResponse)
		if response == nil {
			return fmt.Errorf("DescribeVpcs returned an unexpected response type %T", raw)
		}
		return nil
	})
	return response, err
}

// polarDBKnowledgeSpaceScanDone reports whether a page loop reached the last page.
// The scan is driven by the response's TotalCount with the page size the server
// actually used (it may shrink the requested one) and always ends on an empty page,
// so a server that ignores or defaults the pagination parameters still gets fully
// scanned instead of silently stopping after the first short page.
func polarDBKnowledgeSpaceScanDone(itemCount, page, totalCount, pageSize int) bool {
	if pageSize <= 0 {
		pageSize = 50
	}
	return itemCount == 0 || (totalCount > 0 && page*pageSize >= totalCount)
}

// polarDBKnowledgeSpaceFindVSwitch returns the first available vswitch of the VPC and
// its zone, or empty strings when the VPC has none. The VpcId filter is re-checked
// client side so a dropped filter can never resolve to another VPC's vswitch.
func polarDBKnowledgeSpaceFindVSwitch(client *connectivity.AliyunClient, vpcId string) (string, string, error) {
	for page := 1; page <= 50; page++ {
		request := vpc.CreateDescribeVSwitchesRequest()
		request.RegionId = polarDBKnowledgeSpaceRegion
		request.VpcId = vpcId
		request.PageSize = requests.NewInteger(50)
		request.PageNumber = requests.NewInteger(page)
		var response *vpc.DescribeVSwitchesResponse
		invoker := helper.NewInvoker()
		err := invoker.Run(func() error {
			raw, err := client.VpcSdkRpc(request, vpc.CreateDescribeVSwitchesResponse())
			if err != nil {
				return fmt.Errorf("calling DescribeVSwitches: %w", err)
			}
			response, _ = raw.(*vpc.DescribeVSwitchesResponse)
			if response == nil {
				return fmt.Errorf("DescribeVSwitches returned an unexpected response type %T", raw)
			}
			return nil
		})
		if err != nil {
			return "", "", err
		}
		items := response.VSwitches.VSwitch
		for _, object := range items {
			if object.VpcId != vpcId || object.VSwitchId == "" || object.ZoneId == "" || object.Status != "Available" {
				continue
			}
			return object.VSwitchId, object.ZoneId, nil
		}
		if polarDBKnowledgeSpaceScanDone(len(items), page, response.TotalCount, response.PageSize) {
			break
		}
	}
	return "", "", nil
}

// polarDBKnowledgeSpaceFindSecurityGroup returns a user-managed security group of
// the VPC, or an empty string when the VPC has none. CreateKnowledgeSpace rejects
// security groups managed by a cloud service (InvalidSecurityGroupId.ServiceManaged,
// "Select a non-managed security group in the requested VPC that supports
// PrivateLink"), so service-managed groups are never returned even as the fallback.
// Groups created by other tests are sweepable debris, so a group whose name does
// not carry the test prefixes is preferred. The VpcId filter is re-checked client
// side so a dropped filter can never resolve to another VPC's security group.
func polarDBKnowledgeSpaceFindSecurityGroup(client *connectivity.AliyunClient, vpcId string) (string, error) {
	var fallback string
	for page := 1; page <= 50; page++ {
		request := ecs.CreateDescribeSecurityGroupsRequest()
		request.RegionId = polarDBKnowledgeSpaceRegion
		request.VpcId = vpcId
		request.PageSize = requests.NewInteger(50)
		request.PageNumber = requests.NewInteger(page)
		var response *ecs.DescribeSecurityGroupsResponse
		invoker := helper.NewInvoker()
		err := invoker.Run(func() error {
			raw, err := client.EcsSdkRpc(request, ecs.CreateDescribeSecurityGroupsResponse())
			if err != nil {
				return fmt.Errorf("calling DescribeSecurityGroups: %w", err)
			}
			response, _ = raw.(*ecs.DescribeSecurityGroupsResponse)
			if response == nil {
				return fmt.Errorf("DescribeSecurityGroups returned an unexpected response type %T", raw)
			}
			return nil
		})
		if err != nil {
			return "", err
		}
		items := response.SecurityGroups.SecurityGroup
		for _, object := range items {
			if object.VpcId != vpcId || object.SecurityGroupId == "" || object.ServiceManaged {
				continue
			}
			if polarDBKnowledgeSpaceLooksLikeTestName(object.SecurityGroupName) {
				if fallback == "" {
					fallback = object.SecurityGroupId
				}
				continue
			}
			return object.SecurityGroupId, nil
		}
		if polarDBKnowledgeSpaceScanDone(len(items), page, response.TotalCount, response.PageSize) {
			break
		}
	}
	return fallback, nil
}

func polarDBKnowledgeSpaceCreateBucket(client *connectivity.AliyunClient, bucket string) error {
	_, err := client.WithOssClient(func(ossClient *oss.Client) (interface{}, error) {
		return nil, ossClient.CreateBucket(bucket)
	})
	return err
}

// polarDBKnowledgeSpaceDeleteBucket empties the bucket before deleting it. The
// KnowledgeSpace ingestion setup leaves objects behind, so a plain DeleteBucket answers
// BucketNotEmpty (409) and the teardown would report a leak that is actually expected
// product behavior.
func polarDBKnowledgeSpaceDeleteBucket(client *connectivity.AliyunClient, bucket string) error {
	_, err := client.WithOssBucketByName(bucket, func(bucketHandle *oss.Bucket) (interface{}, error) {
		nextMarker := ""
		for {
			var options []oss.Option
			if nextMarker != "" {
				options = append(options, oss.Marker(nextMarker))
			}
			response, err := bucketHandle.ListObjects(options...)
			if err != nil {
				return nil, err
			}
			for _, object := range response.Objects {
				if err := bucketHandle.DeleteObject(object.Key); err != nil {
					return nil, err
				}
			}
			nextMarker = response.NextMarker
			if nextMarker == "" {
				break
			}
		}
		// DeleteBucket lives on the embedded oss.Client, not on the bucket handle.
		return nil, bucketHandle.Client.DeleteBucket(bucket)
	})
	return err
}

// polarDBKnowledgeSpaceCreateSpace calls CreateKnowledgeSpace. OSSAccessKey and
// OSSSecretKey must be durable keys with OSS permissions; the provider's static keys
// are used, and a credentials setup that provides none is a fixture precondition
// failure rather than something the test can work around.
func polarDBKnowledgeSpaceCreateSpace(ctx context.Context, client *connectivity.AliyunClient, name, bucket, vpcId, vswId, zoneId, sgId string) (string, string, error) {
	if client.AccessKey == "" || client.SecretKey == "" {
		return "", "", fmt.Errorf("the KnowledgeSpace fixture needs static ALICLOUD_ACCESS_KEY/ALICLOUD_SECRET_KEY credentials to pass OSSAccessKey/OSSSecretKey; the provider was configured without them")
	}
	action := "CreateKnowledgeSpace"
	request := map[string]interface{}{
		"RegionId":           polarDBKnowledgeSpaceRegion,
		"ZoneId":             zoneId,
		"Name":               name,
		"EmbeddingModel":     "qwen3.7-text-embedding",
		"EmbeddingDimension": 1024,
		"ShardingStrategy":   "hierarchical",
		"ShardingSize":       512,
		"OSSBucket":          bucket,
		"OSSAccessKey":       client.AccessKey,
		"OSSSecretKey":       client.SecretKey,
		"VpcId":              vpcId,
		"VSwitchId":          vswId,
		"SecurityGroupId":    sgId,
	}
	response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	}, 10*time.Minute, helper.NeedRetry)
	if err != nil {
		return "", "", err
	}
	spaceId, _ := response["KnowledgeSpaceId"].(string)
	if spaceId == "" {
		return "", "", fmt.Errorf("%s returned no KnowledgeSpaceId: %v", action, response)
	}
	clusterId, _ := response["DBClusterId"].(string)
	return spaceId, clusterId, nil
}

// polarDBKnowledgeSpaceWaitActivation polls DescribeKnowledgeSpaceAttribute until the
// space reports Status Activation. The space provisions a paid DBCluster, so this can
// take many minutes; every other status keeps polling and the deadline bounds the wait.
func polarDBKnowledgeSpaceWaitActivation(ctx context.Context, client *connectivity.AliyunClient, spaceId string) error {
	action := "DescribeKnowledgeSpaceAttribute"
	request := map[string]interface{}{
		"RegionId":         polarDBKnowledgeSpaceRegion,
		"KnowledgeSpaceId": spaceId,
	}
	deadline := time.Now().Add(30 * time.Minute)
	for {
		response, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
			return client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
		}, 2*time.Minute, helper.NeedRetry)
		if err != nil {
			return err
		}
		if status, _ := response["Status"].(string); status == "Activation" {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("waiting for KnowledgeSpace %s to become Activation: last status %v", spaceId, response["Status"])
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Second):
		}
	}
}

// polarDBKnowledgeSpaceDBClusterNotFoundCodes are the not-found codes that
// DeleteDBCluster and DescribeDBClusters return once the cluster is gone.
var polarDBKnowledgeSpaceDBClusterNotFoundCodes = []string{"InvalidDBClusterId.NotFound", "InvalidDBCluster.NotFound"}

// polarDBKnowledgeSpaceDeleteCluster deletes the space's auto-provisioned DBCluster and
// waits until it disappears from DescribeDBClusters, so the release only returns once
// the cluster's billing has actually stopped.
func polarDBKnowledgeSpaceDeleteCluster(ctx context.Context, client *connectivity.AliyunClient, clusterId string) error {
	if clusterId == "" {
		return nil
	}
	action := "DeleteDBCluster"
	request := map[string]interface{}{
		"RegionId":    polarDBKnowledgeSpaceRegion,
		"DBClusterId": clusterId,
	}
	if _, err := helper.RetryRpcPost(ctx, action, func() (map[string]interface{}, error) {
		return client.RpcPost("polardb", "2017-08-01", action, nil, request, false)
	}, 5*time.Minute, helper.NeedRetry); err != nil {
		// A cluster that is already gone (for example reclaimed or removed
		// outside this fixture) has no billing left to stop, so the delete
		// succeeds instead of failing the test during cleanup.
		if errs.IsExpectedErrors(err, polarDBKnowledgeSpaceDBClusterNotFoundCodes) {
			return nil
		}
		return err
	}

	describeAction := "DescribeDBClusters"
	describeRequest := map[string]interface{}{
		"RegionId":     polarDBKnowledgeSpaceRegion,
		"DBClusterIds": clusterId,
	}
	deadline := time.Now().Add(20 * time.Minute)
	for {
		response, err := helper.RetryRpcPost(ctx, describeAction, func() (map[string]interface{}, error) {
			return client.RpcPost("polardb", "2017-08-01", describeAction, nil, describeRequest, false)
		}, 2*time.Minute, helper.NeedRetry)
		if err != nil {
			if errs.IsExpectedErrors(err, polarDBKnowledgeSpaceDBClusterNotFoundCodes) {
				return nil
			}
			return err
		}
		// DescribeDBClusters wraps the collection as $.Items.DBCluster, unlike the
		// knowledge base APIs whose Items is a flat list. The shape is checked layer
		// by layer: only a contract-valid empty collection means the cluster is gone,
		// while an abnormal response shape returns an error instead of panicking and
		// blocking the paid cluster and bucket cleanup.
		items, err := polarDBKnowledgeSpaceDBClusterItems(response)
		if err != nil {
			return err
		}
		found := false
		for _, object := range items {
			if id, _ := object["DBClusterId"].(string); id == clusterId {
				found = true
				break
			}
		}
		if !found {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("waiting for DBCluster %s to disappear", clusterId)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(15 * time.Second):
		}
	}
}

// polarDBKnowledgeSpaceDeleteRemainingBases deletes every knowledge base still present
// in the fixture's space. resource.Test destroys the knowledge bases on the normal
// path; this covers failed or skipped runs so the DBCluster can be released anyway.
func polarDBKnowledgeSpaceDeleteRemainingBases(ctx context.Context, client *connectivity.AliyunClient, spaceId string) error {
	service := polardb.NewService(client)
	objects, err := service.ListKnowledgeBases(ctx, map[string]interface{}{
		"KnowledgeSpaceId": spaceId,
	})
	if err != nil {
		return err
	}
	var errs []string
	for _, object := range objects {
		id, _ := object["KnowledgeBaseId"].(string)
		if id == "" {
			continue
		}
		if _, err := service.DeleteKnowledgeBase(ctx, map[string]interface{}{"KnowledgeBaseId": id}); err != nil {
			if polardb.IsKnowledgeBaseNotFound(err) {
				continue
			}
			errs = append(errs, fmt.Sprintf("deleting knowledge base %s: %v", id, err))
			continue
		}
		if err := polarDBKnowledgeSpaceWaitBaseDeleted(ctx, service, id, 10*time.Minute); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// polarDBKnowledgeSpaceWaitBaseDeleted polls the attribute read until the knowledge base
// is gone. DeleteKnowledgeBase only accepts the request, so the DBCluster release could
// otherwise race an in-flight delete.
func polarDBKnowledgeSpaceWaitBaseDeleted(ctx context.Context, service *polardb.Service, id string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		_, err := service.DescribeKnowledgeBaseAttributeContext(ctx, id)
		if err != nil && polardb.IsKnowledgeBaseNotFound(err) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("reading knowledge base %s while waiting for deletion: %w", id, err)
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("waiting for knowledge base %s to disappear", id)
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}

// testSweepPolarDBKnowledgeBases deletes leftover knowledge bases whose names match the
// ACC or documentation example prefixes. KnowledgeSpace itself has no list API, so
// orphaned spaces, their DBClusters or their protected privatelink endpoints cannot be
// discovered here; the latter two are reclaimed by the PolarDB service.
func testSweepPolarDBKnowledgeBases(region string) error {
	if region != polarDBKnowledgeSpaceRegion {
		log.Printf("[INFO] Skipping the alicloud_polardb_knowledge_base sweeper in %s: the fixture only creates knowledge bases in %s", region, polarDBKnowledgeSpaceRegion)
		return nil
	}
	client, err := sweep.SharedClientForRegion(region)
	if err != nil {
		return fmt.Errorf("error getting Alicloud client: %s", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
	defer cancel()

	service := polardb.NewService(client.(*connectivity.AliyunClient))
	prefixes := []string{"tf-testacc", "tf_testacc", "terraform-example"}
	objects, err := service.ListKnowledgeBases(ctx, map[string]interface{}{})
	if err != nil {
		return fmt.Errorf("listing PolarDB Knowledge Bases: %w", err)
	}
	var errs []string
	for _, object := range objects {
		id, _ := object["KnowledgeBaseId"].(string)
		name, _ := object["Name"].(string)
		if id == "" {
			continue
		}
		matched := false
		for _, prefix := range prefixes {
			if strings.HasPrefix(strings.ToLower(name), prefix) {
				matched = true
				break
			}
		}
		if !matched {
			log.Printf("[INFO] Skipping PolarDB Knowledge Base %s: %s", id, name)
			continue
		}
		if _, err := service.DeleteKnowledgeBase(ctx, map[string]interface{}{"KnowledgeBaseId": id}); err != nil {
			if polardb.IsKnowledgeBaseNotFound(err) {
				continue
			}
			errs = append(errs, fmt.Sprintf("deleting PolarDB Knowledge Base %s: %v", id, err))
			continue
		}
		log.Printf("[INFO] Delete PolarDB Knowledge Base success: %s", id)
	}
	if len(errs) > 0 {
		return fmt.Errorf("%s", strings.Join(errs, "; "))
	}
	return nil
}

// polarDBKnowledgeSpaceDBClusterItems extracts the DBCluster objects from a
// DescribeDBClusters response. A missing or null Items wrapper, or a missing, null or
// empty DBCluster list, is a valid empty collection; every other shape is reported as an
// error so an unexpected response can never panic or masquerade as a deleted cluster.
func polarDBKnowledgeSpaceDBClusterItems(response map[string]interface{}) ([]map[string]interface{}, error) {
	rawItems, exists := response["Items"]
	if !exists || rawItems == nil {
		return nil, nil
	}
	wrapper, ok := rawItems.(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("DescribeDBClusters: response Items has unexpected type %T, want object", rawItems)
	}
	rawClusters, exists := wrapper["DBCluster"]
	if !exists || rawClusters == nil {
		return nil, nil
	}
	switch typed := rawClusters.(type) {
	case []interface{}:
		items := make([]map[string]interface{}, 0, len(typed))
		for index, rawItem := range typed {
			object, ok := rawItem.(map[string]interface{})
			if !ok {
				return nil, fmt.Errorf("DescribeDBClusters: response Items.DBCluster[%d] has unexpected type %T, want object", index, rawItem)
			}
			items = append(items, object)
		}
		return items, nil
	case []map[string]interface{}:
		return typed, nil
	default:
		return nil, fmt.Errorf("DescribeDBClusters: response Items.DBCluster has unexpected type %T, want array", rawClusters)
	}
}

func TestUnitPolarDBKnowledgeBaseExternalFixturesRequireOptIn(t *testing.T) {
	t.Setenv(resource.EnvTfAcc, "")
	if knowledgeBaseExternalFixturesEnabled() {
		t.Fatal("KnowledgeSpace fixture must stay disabled when TF_ACC is not set")
	}
	t.Setenv(resource.EnvTfAcc, "1")
	if !knowledgeBaseExternalFixturesEnabled() {
		t.Fatal("KnowledgeSpace fixture must be enabled once TF_ACC is set")
	}
}

func TestUnitPolarDBKnowledgeSpaceDBClusterItems(t *testing.T) {
	normal := map[string]interface{}{
		"Items": map[string]interface{}{
			"DBCluster": []interface{}{
				map[string]interface{}{"DBClusterId": "pc-1"},
			},
		},
	}
	items, err := polarDBKnowledgeSpaceDBClusterItems(normal)
	if err != nil {
		t.Fatalf("normal response returned error: %v", err)
	}
	if len(items) != 1 || items[0]["DBClusterId"] != "pc-1" {
		t.Fatalf("normal response returned unexpected items: %#v", items)
	}
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "missing Items", response: map[string]interface{}{}},
		{name: "nil Items", response: map[string]interface{}{"Items": nil}},
		{name: "wrapper without DBCluster", response: map[string]interface{}{"Items": map[string]interface{}{}}},
		{name: "nil DBCluster", response: map[string]interface{}{"Items": map[string]interface{}{"DBCluster": nil}}},
		{name: "empty DBCluster array", response: map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := polarDBKnowledgeSpaceDBClusterItems(tc.response)
			if err != nil {
				t.Fatalf("valid empty collection returned error: %v", err)
			}
			if len(got) != 0 {
				t.Fatalf("valid empty collection returned %d items", len(got))
			}
		})
	}
	for _, tc := range []struct {
		name     string
		response map[string]interface{}
	}{
		{name: "Items is array", response: map[string]interface{}{"Items": []interface{}{}}},
		{name: "Items is scalar", response: map[string]interface{}{"Items": "unexpected"}},
		{name: "DBCluster is object", response: map[string]interface{}{"Items": map[string]interface{}{"DBCluster": map[string]interface{}{"DBClusterId": "pc-1"}}}},
		{name: "DBCluster element is scalar", response: map[string]interface{}{"Items": map[string]interface{}{"DBCluster": []interface{}{"pc-1"}}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := polarDBKnowledgeSpaceDBClusterItems(tc.response); err == nil {
				t.Fatal("abnormal response shape must return an error")
			}
		})
	}
}
