package slb

import (
	"errors"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/aliyun/alibaba-cloud-sdk-go/sdk/requests"
	"github.com/aliyun/alibaba-cloud-sdk-go/services/slb"
	tfclient "github.com/aliyun/terraform-provider-alicloud/alicloud/client"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/client/config"
	"github.com/aliyun/terraform-provider-alicloud/alicloud/errs"
	"github.com/stretchr/testify/assert"
)

// TestUnitWaitForSlbServerCertificate guards the Deleted semantics fixed for
// review finding F-08: a Deleted wait only completes once Describe stops
// returning the certificate. The waiter previously returned nil as soon as
// Describe still returned the certificate, so a delete whose effect was not
// yet visible was reported as done. DescribeSlbServerCertificate is patched
// via gomonkey so the cases run offline without cloud credentials.

func TestUnitWaitForSlbServerCertificate(t *testing.T) {
	rawClient, err := unitTestMockClient()
	if err != nil {
		t.Fatalf("failed to build mock client: %s", err)
	}
	slbService := NewService(rawClient)

	t.Run("Deleted completes once the certificate disappears", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSlbServerCertificate", func(_ *Service, _ string) (*slb.ServerCertificate, error) {
			return nil, errs.WrapErrorf(errs.NotFoundErr("SlbServerCertificate", "MockServerCertificateId"), errs.NotFoundMsg, errs.ProviderERROR)
		})
		defer patches.Reset()
		assert.Nil(t, slbService.WaitForSlbServerCertificate("MockServerCertificateId", Deleted, 1))
	})

	t.Run("Deleted keeps waiting while the certificate is still visible", func(t *testing.T) {
		var describeCalls int
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSlbServerCertificate", func(_ *Service, _ string) (*slb.ServerCertificate, error) {
			describeCalls++
			return &slb.ServerCertificate{ServerCertificateId: "MockServerCertificateId"}, nil
		})
		defer patches.Reset()
		waitErr := slbService.WaitForSlbServerCertificate("MockServerCertificateId", Deleted, 1)
		// The waiter must not report completion while the certificate is still
		// returned: the budget ends with a timeout error instead of nil.
		assert.NotNil(t, waitErr)
		assert.GreaterOrEqual(t, describeCalls, 2)
	})

	t.Run("Non-Deleted status completes when the certificate is visible", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSlbServerCertificate", func(_ *Service, _ string) (*slb.ServerCertificate, error) {
			return &slb.ServerCertificate{ServerCertificateId: "MockServerCertificateId"}, nil
		})
		defer patches.Reset()
		assert.Nil(t, slbService.WaitForSlbServerCertificate("MockServerCertificateId", Running, 1))
	})

	t.Run("Non-NotFound describe errors are surfaced immediately", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&Service{}), "DescribeSlbServerCertificate", func(_ *Service, _ string) (*slb.ServerCertificate, error) {
			return nil, errs.WrapError(errors.New("mock describe failure"))
		})
		defer patches.Reset()
		assert.NotNil(t, slbService.WaitForSlbServerCertificate("MockServerCertificateId", Deleted, 1))
	})
}

func TestUnitDescribeSlbListenerEndpointError(t *testing.T) {
	rawClient, err := unitTestMockClient()
	if err != nil {
		t.Fatalf("failed to build mock client: %s", err)
	}
	slbService := NewService(rawClient)

	t.Run("endpoint resolution failure returns an error without dereferencing a nil request", func(t *testing.T) {
		patches := gomonkey.ApplyMethod(reflect.TypeOf(&tfclient.AliyunClient{}), "NewCommonRequest", func(_ *tfclient.AliyunClient, product, serviceCode, schema string, apiVersion config.ApiVersion) (*requests.CommonRequest, error) {
			return nil, errors.New("mock endpoint resolution failure")
		})
		defer patches.Reset()
		listener, describeErr := slbService.DescribeSlbListener("lb-mock:https:443")
		assert.Nil(t, listener)
		assert.Error(t, describeErr)
	})

	t.Run("malformed listener id returns a parse error", func(t *testing.T) {
		listener, describeErr := slbService.DescribeSlbListener("lb-mock")
		assert.Nil(t, listener)
		assert.Error(t, describeErr)
	})
}
