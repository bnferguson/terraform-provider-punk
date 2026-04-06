package planmodifiers

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestRequiresReplaceIfValuesNotNull(t *testing.T) {
	tests := []struct {
		name            string
		state           types.Map
		plan            types.Map
		wantReplace     bool
	}{
		{
			name:        "both null",
			state:       types.MapNull(types.StringType),
			plan:        types.MapNull(types.StringType),
			wantReplace: false,
		},
		{
			name:  "state null",
			state: types.MapNull(types.StringType),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			wantReplace: false,
		},
		{
			name: "plan null",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan:        types.MapNull(types.StringType),
			wantReplace: false,
		},
		{
			name: "equal values",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			wantReplace: false,
		},
		{
			name: "value changed",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("2"),
			}),
			wantReplace: true,
		},
		{
			name: "key added with non-null value",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
				"b": types.StringValue("2"),
			}),
			wantReplace: true,
		},
		{
			name: "key removed with non-null value",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
				"b": types.StringValue("2"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			wantReplace: true,
		},
		{
			name: "null value in plan ignored",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
				"b": types.StringNull(),
			}),
			wantReplace: false,
		},
		{
			name: "null value in state ignored",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
				"b": types.StringNull(),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			wantReplace: false,
		},
		{
			name: "key added with null value",
			state: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
			}),
			plan: types.MapValueMust(types.StringType, map[string]attr.Value{
				"a": types.StringValue("1"),
				"b": types.StringNull(),
			}),
			wantReplace: false,
		},
		{
			name:        "both empty maps",
			state:       types.MapValueMust(types.StringType, map[string]attr.Value{}),
			plan:        types.MapValueMust(types.StringType, map[string]attr.Value{}),
			wantReplace: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			req := planmodifier.MapRequest{
				StateValue: tt.state,
				PlanValue:  tt.plan,
			}
			resp := &planmodifier.MapResponse{}

			RequiresReplaceIfValuesNotNull().PlanModifyMap(context.Background(), req, resp)

			if resp.RequiresReplace != tt.wantReplace {
				t.Errorf("RequiresReplace = %v, want %v", resp.RequiresReplace, tt.wantReplace)
			}
		})
	}
}
