package planmodifiers

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// RequiresReplaceIfValuesNotNull returns a plan modifier that requires
// resource replacement if any non-null values in the keepers map change.
func RequiresReplaceIfValuesNotNull() planmodifier.Map {
	return requiresReplaceIfValuesNotNull{}
}

type requiresReplaceIfValuesNotNull struct{}

func (r requiresReplaceIfValuesNotNull) Description(_ context.Context) string {
	return "If any non-null values in the map change, the resource is replaced."
}

func (r requiresReplaceIfValuesNotNull) MarkdownDescription(ctx context.Context) string {
	return r.Description(ctx)
}

func (r requiresReplaceIfValuesNotNull) PlanModifyMap(ctx context.Context, req planmodifier.MapRequest, resp *planmodifier.MapResponse) {
	if req.StateValue.IsNull() || req.PlanValue.IsNull() {
		return
	}

	stateElements := req.StateValue.Elements()
	planElements := req.PlanValue.Elements()

	for key, planVal := range planElements {
		str, ok := planVal.(types.String)
		if !ok || str.IsNull() {
			continue
		}

		stateVal, exists := stateElements[key]
		if !exists {
			resp.RequiresReplace = true
			return
		}

		if !valuesEqual(stateVal, planVal) {
			resp.RequiresReplace = true
			return
		}
	}

	for key, stateVal := range stateElements {
		str, ok := stateVal.(types.String)
		if !ok || str.IsNull() {
			continue
		}

		if _, exists := planElements[key]; !exists {
			resp.RequiresReplace = true
			return
		}
	}
}

func valuesEqual(a, b attr.Value) bool {
	aStr, aOk := a.(types.String)
	bStr, bOk := b.(types.String)
	if !aOk || !bOk {
		return false
	}
	return aStr.Equal(bStr)
}
