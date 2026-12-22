package provider

import (
	"context"
	"errors"
	"fmt"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"regexp"
)

type configResource struct {
	kind   string
	client *Client
}

func (r *configResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_" + r.kind
}
func defaultString(value, description string) schema.StringAttribute {
	return schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString(value), Description: description}
}
func (r *configResource) fields() []string {
	if r.kind == "project" {
		return []string{"id", "organization_id", "name", "description"}
	}
	return []string{"id", "project_id", "name", "environment", "engine", "engine_version", "repository", "branch", "working_directory", "github_connection_id", "azure_connection_id", "cloud_provider", "aws_connection_id"}
}
func (r *configResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "name": schema.StringAttribute{Required: true}}
	parent := "organization_id"
	if r.kind == "workspace" {
		parent = "project_id"
	}
	attrs[parent] = schema.StringAttribute{Required: true, Description: "Parent identifier. Changing it creates a replacement.", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	if r.kind == "project" {
		attrs["description"] = defaultString("", "Project description.")
	} else {
		for key, value := range map[string]string{"environment": "dev", "engine": "terraform", "engine_version": "1.9.8", "repository": "", "branch": "main", "working_directory": ".", "github_connection_id": "", "azure_connection_id": "", "cloud_provider": "azure", "aws_connection_id": ""} {
			attrs[key] = defaultString(value, "Workspace "+key+". Connection IDs must belong to the same organization.")
		}
		attrs["github_connection_id"] = defaultString("", "Source connection ID for GitHub, GitLab or Azure DevOps. The legacy attribute name is retained for compatibility.")
		attrs["azure_connection_id"] = defaultString("", "Azure identity for Blob state storage, required for both Azure and AWS execution.")
		attrs["cloud_provider"] = defaultString("azure", "Cloud provider for infrastructure resources: azure or aws.")
		attrs["aws_connection_id"] = defaultString("", "Organization AWS connection used when cloud_provider is aws.")
	}
	resp.Schema = schema.Schema{Description: "Manages NextDigi " + r.kind + " configuration. Destroy archives the record and is blocked when infrastructure state or active runs remain; it does not destroy cloud resources.", Attributes: attrs}
}
func (r *configResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	var ok bool
	r.client, ok = req.ProviderData.(*Client)
	if !ok {
		resp.Diagnostics.AddError("Invalid client", "Unexpected provider configuration")
	}
}

type attributeGetter func(context.Context, path.Path, any) diag.Diagnostics

func (r *configResource) values(ctx context.Context, get attributeGetter, diagnostics *diag.Diagnostics) map[string]any {
	body := map[string]any{}
	for _, key := range r.fields() {
		if key == "id" {
			continue
		}
		var v types.String
		diagnostics.Append(get(ctx, path.Root(key), &v)...)
		if v.IsUnknown() {
			diagnostics.AddError("Unknown configuration", key+" must be known before this operation")
			continue
		}
		if key == "github_connection_id" || key == "azure_connection_id" || key == "aws_connection_id" {
			if v.ValueString() == "" {
				body[key] = nil
				continue
			}
		}
		body[key] = v.ValueString()
	}
	return body
}
func (r *configResource) set(ctx context.Context, state *tfsdk.State, data map[string]any, diagnostics *diag.Diagnostics) {
	for _, key := range r.fields() {
		v, _ := data[key].(string)
		diagnostics.Append(state.SetAttribute(ctx, path.Root(key), v)...)
	}
}
func validID(value string) bool { return regexp.MustCompile(`^[a-f0-9-]{36}$`).MatchString(value) }
func (r *configResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	body := r.values(ctx, req.Plan.GetAttribute, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	parent := "organization_id"
	route := "/organizations/"
	if r.kind == "workspace" {
		parent = "project_id"
		route = "/projects/"
	}
	id, _ := body[parent].(string)
	if !validID(id) {
		resp.Diagnostics.AddError("Invalid parent identifier", "Select a valid "+parent+" from NextDigi.")
		return
	}
	delete(body, parent)
	data, err := r.client.request(ctx, "POST", route+id+"/"+r.kind+"s", body)
	if err != nil {
		resp.Diagnostics.AddError("Create failed", err.Error())
		return
	}
	r.set(ctx, &resp.State, data, &resp.Diagnostics)
}
func (r *configResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !validID(id.ValueString()) {
		resp.Diagnostics.AddError("Invalid identifier", "The resource identifier is not a NextDigi UUID.")
		return
	}
	data, err := r.client.request(ctx, "GET", "/"+r.kind+"s/"+id.ValueString(), nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == 404 {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Read failed", err.Error())
		return
	}
	if data["archived"] == true {
		resp.State.RemoveResource(ctx)
		return
	}
	r.set(ctx, &resp.State, data, &resp.Diagnostics)
}
func (r *configResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	body := r.values(ctx, req.Plan.GetAttribute, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	delete(body, "organization_id")
	delete(body, "project_id")
	// Preserve configuration that this version of the provider does not own. Secret
	// values remain null; the API preserves their encrypted values on update.
	if r.kind == "workspace" {
		current, err := r.client.request(ctx, "GET", "/workspaces/"+id.ValueString(), nil)
		if err != nil {
			resp.Diagnostics.AddError("Read before update failed", err.Error())
			return
		}
		for _, key := range []string{"variables", "environment_variables", "runner_id", "module_version_id"} {
			if v, ok := current[key]; ok {
				body[key] = v
			}
		}
		if st, ok := current["state"].(map[string]any); ok {
			state := map[string]any{}
			for _, key := range []string{"resource_group_name", "storage_account_name", "container_name"} {
				if v, ok := st[key]; ok {
					state[key] = v
				}
			}
			body["state"] = state
		}
	}
	data, err := r.client.request(ctx, "PATCH", "/"+r.kind+"s/"+id.ValueString(), body)
	if err != nil {
		resp.Diagnostics.AddError("Update failed", err.Error())
		return
	}
	r.set(ctx, &resp.State, data, &resp.Diagnostics)
}
func (r *configResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var id types.String
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, path.Root("id"), &id)...)
	if resp.Diagnostics.HasError() {
		return
	}
	_, err := r.client.request(ctx, "DELETE", "/"+r.kind+"s/"+id.ValueString(), nil)
	var apiErr *APIError
	if errors.As(err, &apiErr) && apiErr.Status == 404 {
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Archive failed", err.Error())
	}
}
func (r *configResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !validID(req.ID) {
		resp.Diagnostics.AddError("Invalid import identifier", fmt.Sprintf("Import the NextDigi %s UUID.", r.kind))
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
