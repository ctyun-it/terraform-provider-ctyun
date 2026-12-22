package acctest

import (
	"fmt"
	"github.com/ctyun-it/terraform-provider-ctyun/internal/extend/terraform"
	"github.com/ctyun-it/terraform-provider-ctyun/internal/service"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	fmt.Println("Starting Terraform AccTest")
	exitCode := m.Run()
	os.Exit(exitCode)
}

func runTest(t *testing.T) {
	t.Parallel()
	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: service.GetTestAccProtoV6ProviderFactories(),
		Steps: []resource.TestStep{
			{
				ConfigDirectory: config.TestStepDirectory(),
			},
			{
				ConfigDirectory: config.TestStepDirectory(),
			},
		},
	})
}

func TestAccUnifiedGateway(t *testing.T) {
	runTest(t)
}

func TestAccVpcInterconnection(t *testing.T) {
	runTest(t)
}

func TestAccHA(t *testing.T) {
	runTest(t)
}

func TestAccRouteRules(t *testing.T) {
	runTest(t)
}

func TestAccBatchEcs(t *testing.T) {
	runTest(t)
}

func TestAccRegion(t *testing.T) {
	runTest(t)
}

func TestAccAIScript(t *testing.T) {
	runTest(t)
}

func TestResourceEmptyDelete(t *testing.T) {
	dir := "testdata/TestResourceEmptyDelete"

	// 将预置的 test.tfstate 复制为 terraform.tfstate，模拟空删场景
	src := dir + "/test.tfstate"
	dst := dir + "/terraform.tfstate"
	data, err := os.ReadFile(src)
	if err != nil {
		fmt.Printf("read test.tfstate failed: %s\n", err)
		os.Exit(1)
	}
	if err = os.WriteFile(dst, data, 0644); err != nil {
		fmt.Printf("write terraform.tfstate failed: %s\n", err)
		os.Exit(1)
	}
	err = terraform.DestroyResource(dir)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	fmt.Println("TestResourceEmptyDelete Success")
}
