package provider

import (
	"context"
	"runtime"
	"time"

	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/bnferguson/terraform-provider-punk/internal/planmodifiers"
)

var _ resource.Resource = (*trashResource)(nil)

type trashResource struct{}

type trashModel struct {
	ID         types.String `tfsdk:"id"`
	Keepers    types.Map    `tfsdk:"keepers"`
	CPUSeconds types.Int64  `tfsdk:"cpu_seconds"`
	MemoryMB   types.Int64  `tfsdk:"memory_mb"`
}

func NewTrashResource() resource.Resource {
	return &trashResource{}
}

func (r *trashResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_trash"
}

func (r *trashResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Thrashes CPU and memory during creation. Pure chaos.",
		Attributes: map[string]schema.Attribute{
			"keepers": schema.MapAttribute{
				Description: "Arbitrary map of values that, when changed, triggers re-thrashing.",
				ElementType: types.StringType,
				Optional:    true,
				PlanModifiers: []planmodifier.Map{
					planmodifiers.RequiresReplaceIfValuesNotNull(),
				},
			},
			"cpu_seconds": schema.Int64Attribute{
				Description: "How many seconds to burn CPU during create. Defaults to 5.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(5),
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"memory_mb": schema.Int64Attribute{
				Description: "How many MiB of memory to allocate and hold during create. Defaults to 64.",
				Optional:    true,
				Computed:    true,
				Default:     int64default.StaticInt64(64),
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
			"id": schema.StringAttribute{
				Description: "A unique identifier for the thrash run.",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
		},
	}
}

func (r *trashResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan trashModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	cpuSeconds := int(plan.CPUSeconds.ValueInt64())
	memoryMB := int(plan.MemoryMB.ValueInt64())

	if cpuSeconds < 0 {
		resp.Diagnostics.AddError("invalid cpu_seconds", "must be >= 0")
		return
	}
	if memoryMB < 0 {
		resp.Diagnostics.AddError("invalid memory_mb", "must be >= 0")
		return
	}

	// Allocate memory and fill it so the runtime can't optimize it away.
	var ballast []byte
	if memoryMB > 0 {
		ballast = make([]byte, memoryMB*1024*1024)
		for i := range ballast {
			ballast[i] = byte(i % 256)
		}
	}

	// Burn CPU across all available cores.
	if cpuSeconds > 0 {
		done := make(chan struct{})
		cores := runtime.NumCPU()
		for range cores {
			go func() {
				for {
					select {
					case <-done:
						return
					default: //nolint:staticcheck // intentional busy-loop to burn CPU
					}
				}
			}()
		}
		select {
		case <-time.After(time.Duration(cpuSeconds) * time.Second):
		case <-ctx.Done():
		}
		close(done)
	}

	// Keep a reference so the compiler doesn't elide the allocation.
	runtime.KeepAlive(ballast)
	runtime.GC()

	plan.ID = types.StringValue(uuid.NewString())
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *trashResource) Read(_ context.Context, _ resource.ReadRequest, _ *resource.ReadResponse) {
}

func (r *trashResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

func (r *trashResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
