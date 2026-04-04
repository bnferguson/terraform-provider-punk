package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

func TestAccPunkTrash_ExplicitValues(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "punk_trash" "test" {
  cpu_seconds = 1
  memory_mb   = 1
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidPattern),
					),
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("cpu_seconds"),
						knownvalue.Int64Exact(1),
					),
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("memory_mb"),
						knownvalue.Int64Exact(1),
					),
				},
			},
		},
	})
}

func TestAccPunkTrash_ZeroValues(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "punk_trash" "test" {
  cpu_seconds = 0
  memory_mb   = 0
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(uuidPattern),
					),
				},
			},
		},
	})
}

func TestAccPunkTrash_DefaultValues(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_trash" "test" {}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("cpu_seconds"),
						knownvalue.Int64Exact(5),
					),
					statecheck.ExpectKnownValue("punk_trash.test",
						tfjsonpath.New("memory_mb"),
						knownvalue.Int64Exact(64),
					),
				},
			},
		},
	})
}
