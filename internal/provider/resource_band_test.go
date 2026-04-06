package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccPunkBandName_Defaults(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_band" "test" {}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+wordPattern+`-`+wordPattern+`-`+wordPattern+`$`)),
					),
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("length"),
						knownvalue.Int64Exact(3),
					),
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("separator"),
						knownvalue.StringExact("-"),
					),
				},
			},
		},
	})
}

func TestAccPunkBandName_TwoWords(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_band" "test" { length = 2 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+wordPattern+`-`+wordPattern+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkBandName_CustomSeparator(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_band" "test" { separator = "_" }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+wordPattern+`_`+wordPattern+`_`+wordPattern+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkBandName_WithPrefix(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "punk_band" "test" {
  prefix = "the"
  length = 2
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^the-`+wordPattern+`-`+wordPattern+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkBandName_SingleWord(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_band" "test" { length = 1 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+wordPattern+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkBandName_FourWords(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punk_band" "test" { length = 4 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punk_band.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+wordPattern+`-`+wordPattern+`-`+wordPattern+`-`+wordPattern+`$`)),
					),
				},
			},
		},
	})
}
