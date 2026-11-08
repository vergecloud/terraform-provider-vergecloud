package main

import "text/template"

// scaffoldData is the template input for one generated file.
type scaffoldData struct {
	Package    string
	TypeName   string // vergecloud_waf_rule
	Kind       string // resource | data-source
	Resource   string // waf_rule
	GoType     string // wafRule
	GoExported string // WafRule
	Title      string // Waf rule
	SDKService string // WAFAPI
	Show       string // WafRulesShow
	Index      string // WafRulesIndex
	Store      string // WafRulesStore
	Update     string // WafRulesUpdate
	Destroy    string // WafRulesDestroy
	Read       string // SDK method backing a data source read
}

// resourceTemplate scaffolds a full CRUD resource following the conventions in
// internal/service: typed scalars on the model, JSON strings for nested objects,
// client.SDKError for API failures and 404 handling that drops the resource.
var resourceTemplate = template.Must(template.New("resource").Parse(`package {{.Package}}

import (
	"context"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var (
	_ resource.Resource                = &{{.GoType}}Resource{}
	_ resource.ResourceWithImportState = &{{.GoType}}Resource{}
)

// {{.GoExported}}Resource manages {{.Title}}.
func {{.GoExported}}Resource() resource.Resource {
	return &{{.GoType}}Resource{}
}

type {{.GoType}}Resource struct {
	client *client.Client
}

type {{.GoType}}Model struct {
	ID         types.String ` + "`" + `tfsdk:"id"` + "`" + `
	DomainName types.String ` + "`" + `tfsdk:"domain_name"` + "`" + `
	// TODO(specgen): add the remaining attributes from the SDK model.
}

func (r *{{.GoType}}Resource) Metadata(_ context.Context, req resource.MetadataRequest,
	resp *resource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_{{.Resource}}"
}

func (r *{{.GoType}}Resource) Schema(_ context.Context, _ resource.SchemaRequest,
	resp *resource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "{{.Title}} for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "{{.Title}} identifier.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain the {{.Title}} belongs to.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			// TODO(specgen): declare the remaining attributes.
		},
	}
}

func (r *{{.GoType}}Resource) Configure(_ context.Context, req resource.ConfigureRequest,
	resp *resource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected Resource Configure Type", err.Error())
		return
	}

	r.client = apiClient
}

func (r *{{.GoType}}Resource) Create(ctx context.Context, req resource.CreateRequest,
	resp *resource.CreateResponse,
) {
	var data {{.GoType}}Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().{{.SDKService}}.
		{{.Store}}(r.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to create {{.Title}}: %s", client.SDKError(err, httpResp)))

		return
	}

	created := result.GetData()
	flatten{{.GoExported}}(&created, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *{{.GoType}}Resource) Read(ctx context.Context, req resource.ReadRequest,
	resp *resource.ReadResponse,
) {
	var data {{.GoType}}Model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().{{.SDKService}}.
		{{.Show}}(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			resp.State.RemoveResource(ctx)
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to read {{.Title}}: %s", sdkErr))

		return
	}

	current := result.GetData()
	flatten{{.GoExported}}(&current, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *{{.GoType}}Resource) Update(ctx context.Context, req resource.UpdateRequest,
	resp *resource.UpdateResponse,
) {
	var data {{.GoType}}Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := r.client.SDK().{{.SDKService}}.
		{{.Update}}(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to update {{.Title}}: %s", client.SDKError(err, httpResp)))

		return
	}

	updated := result.GetData()
	flatten{{.GoExported}}(&updated, &data)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *{{.GoType}}Resource) Delete(ctx context.Context, req resource.DeleteRequest,
	resp *resource.DeleteResponse,
) {
	var data {{.GoType}}Model
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	_, httpResp, err := r.client.SDK().{{.SDKService}}.
		{{.Destroy}}(r.client.AuthContext(ctx), data.DomainName.ValueString(), data.ID.ValueString()).
		Execute()
	if err != nil {
		sdkErr := client.SDKError(err, httpResp)
		if client.IsNotFoundError(sdkErr) {
			return
		}

		resp.Diagnostics.AddError("Client Error", fmt.Sprintf("Unable to delete {{.Title}}: %s", sdkErr))
	}
}

func (r *{{.GoType}}Resource) ImportState(ctx context.Context, req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
) {
	parts := strings.Split(req.ID, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid Import ID", "Expected import ID in the form domain_name:id")
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain_name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

// TODO(specgen): replace any with the concrete SDK model and map every field.
func flatten{{.GoExported}}(src any, data *{{.GoType}}Model) {
	_ = src
	_ = data
}
`))

// dataSourceTemplate scaffolds a read-only data source.
var dataSourceTemplate = template.Must(template.New("datasource").Parse(`package {{.Package}}

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/vergecloud/terraform-provider-vergecloud/internal/client"
	"github.com/vergecloud/terraform-provider-vergecloud/internal/tfhelper"
)

var _ datasource.DataSource = &{{.GoType}}DataSource{}

// {{.GoExported}}DataSource reads {{.Title}}.
func {{.GoExported}}DataSource() datasource.DataSource {
	return &{{.GoType}}DataSource{}
}

type {{.GoType}}DataSource struct {
	client *client.Client
}

type {{.GoType}}DataSourceModel struct {
	DomainName types.String ` + "`" + `tfsdk:"domain_name"` + "`" + `
	Items      types.String ` + "`" + `tfsdk:"items"` + "`" + `
}

func (d *{{.GoType}}DataSource) Metadata(_ context.Context, req datasource.MetadataRequest,
	resp *datasource.MetadataResponse,
) {
	resp.TypeName = req.ProviderTypeName + "_{{.Resource}}"
}

func (d *{{.GoType}}DataSource) Schema(_ context.Context, _ datasource.SchemaRequest,
	resp *datasource.SchemaResponse,
) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Read {{.Title}} for a VergeCloud domain.",
		Attributes: map[string]schema.Attribute{
			"domain_name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Domain to read {{.Title}} for.",
			},
			"items": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Raw JSON payload returned by the API.",
			},
		},
	}
}

func (d *{{.GoType}}DataSource) Configure(_ context.Context, req datasource.ConfigureRequest,
	resp *datasource.ConfigureResponse,
) {
	apiClient, err := tfhelper.ClientFromProviderData(req.ProviderData)
	if err != nil {
		resp.Diagnostics.AddError("Unexpected DataSource Configure Type", err.Error())
		return
	}

	d.client = apiClient
}

func (d *{{.GoType}}DataSource) Read(ctx context.Context, req datasource.ReadRequest,
	resp *datasource.ReadResponse,
) {
	var data {{.GoType}}DataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	result, httpResp, err := d.client.SDK().{{.SDKService}}.
		{{.Read}}(d.client.AuthContext(ctx), data.DomainName.ValueString()).
		Execute()
	if err != nil {
		resp.Diagnostics.AddError("Client Error",
			fmt.Sprintf("Unable to read {{.Title}}: %s", client.SDKError(err, httpResp)))

		return
	}

	data.Items = tfhelper.JSONStringOrNull(result.GetData())
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
`))

// exampleTemplate scaffolds the examples/ entry used by tfplugindocs.
var exampleTemplate = template.Must(template.New("example").Parse(
	`{{if eq .Kind "resource"}}resource{{else}}data{{end}} "{{.TypeName}}" "example" {
  domain_name = "example.com"
}
`))

// importTemplate scaffolds the import instructions used by tfplugindocs.
var importTemplate = template.Must(template.New("import").Parse(
	"terraform import {{.TypeName}}.example example.com:id\n"))
