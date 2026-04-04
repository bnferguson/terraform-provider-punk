package provider

import (
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func protoV5ProviderFactories() map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"punkband": providerserver.NewProtocol5WithError(New()),
	}
}

// word matches a lowercase word (letters only, at least 2 chars).
var word = `[a-z]{2,}`

func TestAccPunkbandName_Defaults(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punkband_name" "test" {}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+word+`-`+word+`-`+word+`$`)),
					),
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("length"),
						knownvalue.Int64Exact(3),
					),
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("separator"),
						knownvalue.StringExact("-"),
					),
				},
			},
		},
	})
}

func TestAccPunkbandName_TwoWords(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punkband_name" "test" { length = 2 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+word+`-`+word+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkbandName_CustomSeparator(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punkband_name" "test" { separator = "_" }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+word+`_`+word+`_`+word+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkbandName_WithPrefix(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `
resource "punkband_name" "test" {
  prefix = "the"
  length = 2
}`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^the-`+word+`-`+word+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkbandName_SingleWord(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punkband_name" "test" { length = 1 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+word+`$`)),
					),
				},
			},
		},
	})
}

func TestAccPunkbandName_FourWords(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		ProtoV5ProviderFactories: protoV5ProviderFactories(),
		Steps: []resource.TestStep{
			{
				Config: `resource "punkband_name" "test" { length = 4 }`,
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("punkband_name.test",
						tfjsonpath.New("id"),
						knownvalue.StringRegexp(regexp.MustCompile(`^`+word+`-`+word+`-`+word+`-`+word+`$`)),
					),
				},
			},
		},
	})
}
