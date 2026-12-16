package client

import (
	"errors"
	"strings"
	"sync"
	"testing"

	datahub "github.com/aliyun/aliyun-datahub-sdk-go/datahub"
	credential "github.com/aliyun/credentials-go/credentials"

	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
)

// transitionChainCredential keeps the cached session's validity separate from
// the armed refresh result so only an explicit expiry drives the transition.
type transitionChainCredential struct {
	mu           sync.Mutex
	model        *credential.CredentialModel
	expired      bool
	refreshModel *credential.CredentialModel
	refreshErr   error
}

func chainCredentialModel(accessKey, secretKey, token string) *credential.CredentialModel {
	credentialType := "ram_role_arn"
	return &credential.CredentialModel{
		AccessKeyId:     &accessKey,
		AccessKeySecret: &secretKey,
		SecurityToken:   &token,
		Type:            &credentialType,
	}
}

func (f *transitionChainCredential) GetCredential() (*credential.CredentialModel, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.expired {
		return f.model, nil
	}
	if f.refreshErr != nil {
		return nil, f.refreshErr
	}
	if f.refreshModel != nil {
		f.model = f.refreshModel
		f.refreshModel = nil
	}
	f.expired = false
	return f.model, nil
}

// failNextRefresh arms a failing next hop without expiring the cached session.
func (f *transitionChainCredential) failNextRefresh(err error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refreshErr = err
}

// forceExpire makes the next GetCredential call perform the armed refresh.
func (f *transitionChainCredential) forceExpire() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.expired = true
}

// refreshTo arms a successful whole-chain refresh issuing a new session.
func (f *transitionChainCredential) refreshTo(model *credential.CredentialModel) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.refreshModel = model
}

func (f *transitionChainCredential) GetAccessKeyId() (*string, error) {
	model, err := f.GetCredential()
	if err != nil {
		return nil, err
	}
	return model.AccessKeyId, nil
}

func (f *transitionChainCredential) GetAccessKeySecret() (*string, error) {
	model, err := f.GetCredential()
	if err != nil {
		return nil, err
	}
	return model.AccessKeySecret, nil
}

func (f *transitionChainCredential) GetSecurityToken() (*string, error) {
	model, err := f.GetCredential()
	if err != nil {
		return nil, err
	}
	return model.SecurityToken, nil
}

func (f *transitionChainCredential) GetBearerToken() *string { return nil }
func (f *transitionChainCredential) GetType() *string        { return nil }

const transitionRoleArn = "acs:ram::123456789012:role/first-role"

func transitionChainError() error {
	return errors.New("refresh assume_role chain credential for the primary role \"" + transitionRoleArn + "\" failed")
}

func transitionChainConfig(fake *transitionChainCredential) *config.Config {
	return &config.Config{
		// Stale static fields from the previous session: a consumer mixing
		// these with a refreshed model would combine new AK/SK with an old
		// token, which the assertions below catch.
		AccessKey:       "staleAK",
		SecretKey:       "staleSK",
		SecurityToken:   "staleToken",
		AssumeRoleChain: []config.AssumeRole{{RoleArn: transitionRoleArn}},
		Credential:      fake,
	}
}

// TestUnitNewTeaCommonClientChainStateTransition drives a Tea common consumer
// through the full lifecycle: initial success, a successful refresh (whose
// AK/SK/token must all come from the new model, not the stale config token),
// then session expiry with the next hop failing. The consumer must return the
// role_arn error and must not hand out the old client/session.
func TestUnitNewTeaCommonClientChainStateTransition(t *testing.T) {
	fake := &transitionChainCredential{model: chainCredentialModel("chainAK1", "chainSK1", "chainToken1")}
	client := &AliyunClient{config: transitionChainConfig(fake)}
	endpoint := "ecs.cn-hangzhou.aliyuncs.com"

	conn, err := client.NewTeaCommonClient(endpoint)
	if err != nil {
		t.Fatalf("initial chain resolution should succeed, got %v", err)
	}
	assertTeaClientTriple(t, conn.Credential, "chainAK1", "chainSK1", "chainToken1")

	// The successful refresh also requires an explicit expiry. Its new session
	// must be used as one consistent triple, without the stale config token.
	fake.refreshTo(chainCredentialModel("chainAK2", "chainSK2", "chainToken2"))
	fake.forceExpire()
	refreshed, err := client.NewTeaCommonClient(endpoint)
	if err != nil {
		t.Fatalf("a successful chain refresh should succeed, got %v", err)
	}
	assertTeaClientTriple(t, refreshed.Credential, "chainAK2", "chainSK2", "chainToken2")

	// Arming a failed next hop alone must not invalidate the unexpired session.
	fake.failNextRefresh(transitionChainError())
	beforeExpiry, err := client.NewTeaCommonClient(endpoint)
	if err != nil {
		t.Fatalf("an armed failure must not affect the unexpired session, got %v", err)
	}
	assertTeaClientTriple(t, beforeExpiry.Credential, "chainAK2", "chainSK2", "chainToken2")

	// Once forced to expire, the same consumer surfaces the failing role and
	// does not return a client wrapping the old session.
	fake.forceExpire()
	failed, err := client.NewTeaCommonClient(endpoint)
	if err == nil || !strings.Contains(err.Error(), transitionRoleArn) {
		t.Fatalf("expected the chain refresh error with role_arn, got %v", err)
	}
	if failed != nil {
		t.Fatalf("a failed refresh must not return a client, got %v", failed)
	}
}

func assertTeaClientTriple(t *testing.T, cred credential.Credential, accessKey, secretKey, token string) {
	t.Helper()
	model, err := cred.GetCredential()
	if err != nil {
		t.Fatalf("reading the tea client credential failed: %v", err)
	}
	if *model.AccessKeyId != accessKey || *model.AccessKeySecret != secretKey || *model.SecurityToken != token {
		t.Fatalf("tea client triple must come from one refreshed model: got (%s, %s, %s), want (%s, %s, %s)",
			*model.AccessKeyId, *model.AccessKeySecret, *model.SecurityToken, accessKey, secretKey, token)
	}
}

// TestUnitNewPolarDBDynamoClientChainStateTransition covers a representative
// legacy-SDK consumer over the same state transition: after an initial
// success, a failing refresh returns the role_arn error instead of a client
// that would keep signing with the old session.
func TestUnitNewPolarDBDynamoClientChainStateTransition(t *testing.T) {
	fake := &transitionChainCredential{model: chainCredentialModel("chainAK1", "chainSK1", "chainToken1")}
	client := &AliyunClient{config: transitionChainConfig(fake)}

	if _, err := client.NewPolarDBDynamoClient("polardb-dynamodb.example.com", "", ""); err != nil {
		t.Fatalf("initial chain resolution should succeed, got %v", err)
	}

	fake.failNextRefresh(transitionChainError())
	beforeExpiry, err := client.NewPolarDBDynamoClient("polardb-dynamodb.example.com", "", "")
	if err != nil || beforeExpiry == nil {
		t.Fatalf("an armed failure must not affect the unexpired session: %v, %v", beforeExpiry, err)
	}

	fake.forceExpire()
	conn, err := client.NewPolarDBDynamoClient("polardb-dynamodb.example.com", "", "")
	if err == nil || !strings.Contains(err.Error(), transitionRoleArn) {
		t.Fatalf("expected the chain refresh error with role_arn, got %v", err)
	}
	if conn != nil {
		t.Fatalf("a failed refresh must not return a client reusing the old session")
	}
}

// TestUnitWithDataHubClientChainRefreshFailureDoesNotRunCachedDo covers a
// cached-client consumer: the first call builds and caches the client, and the
// second call succeeds with the unexpired session despite the armed failure.
// After an explicit expiry, the final call returns the role_arn error before
// invoking do, so the cached stale-session client is never served again.
func TestUnitWithDataHubClientChainRefreshFailureDoesNotRunCachedDo(t *testing.T) {
	fake := &transitionChainCredential{model: chainCredentialModel("chainAK1", "chainSK1", "chainToken1")}
	cfg := transitionChainConfig(fake)
	cfg.RegionId = "cn-hangzhou"
	cfg.DatahubEndpoint = "dh-cn-hangzhou.aliyuncs.com"
	client := &AliyunClient{config: cfg, RegionId: "cn-hangzhou"}

	doCalls := 0
	countingDo := func(api datahub.DataHubApi) (interface{}, error) {
		doCalls++
		return nil, nil
	}

	if _, err := client.WithDataHubClient(countingDo); err != nil {
		t.Fatalf("initial chain resolution should succeed, got %v", err)
	}
	if doCalls != 1 {
		t.Fatalf("the initial call must run do once, got %d", doCalls)
	}

	fake.failNextRefresh(transitionChainError())
	if _, err := client.WithDataHubClient(countingDo); err != nil {
		t.Fatalf("an armed failure must not affect the unexpired session, got %v", err)
	}
	if doCalls != 2 {
		t.Fatalf("the unexpired session must still run do, got %d calls", doCalls)
	}

	fake.forceExpire()
	_, err := client.WithDataHubClient(countingDo)
	if err == nil || !strings.Contains(err.Error(), transitionRoleArn) {
		t.Fatalf("expected the chain refresh error with role_arn, got %v", err)
	}
	if doCalls != 2 {
		t.Fatalf("a failing refresh must not run do with the cached stale-session client, got %d calls", doCalls)
	}
}
