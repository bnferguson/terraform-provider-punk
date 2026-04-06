package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov5"
)

func protoV5ProviderFactories() map[string]func() (tfprotov5.ProviderServer, error) {
	return map[string]func() (tfprotov5.ProviderServer, error){
		"punk": providerserver.NewProtocol5WithError(New()),
	}
}

// wordPattern is a regex fragment matching a lowercase word (letters only, at least 2 chars).
var wordPattern = `[a-z]{2,}`
