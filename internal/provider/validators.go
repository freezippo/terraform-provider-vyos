package provider

import (
	"context"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"

	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

// constraint accepts a value if one item of the VyOS constraint accepts it.
type constraint struct{ schema.Constraint }

func (c constraint) Description(context.Context) string         { return c.Text() }
func (c constraint) MarkdownDescription(context.Context) string { return c.Text() }

func (c constraint) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || c.Check(req.ConfigValue.ValueString()) {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", c.Text())
}

func (c constraint) ValidateInt64(_ context.Context, req validator.Int64Request, resp *validator.Int64Response) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || c.Check(strconv.FormatInt(req.ConfigValue.ValueInt64(), 10)) {
		return
	}
	resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", c.Text())
}

// plainText rejects the values that VyOS cannot keep.
type plainText struct{}

const plainTextRule = "The value must not be empty and must not contain a double quote or a line break"

func (plainText) Description(context.Context) string         { return plainTextRule }
func (plainText) MarkdownDescription(context.Context) string { return plainTextRule }

func (plainText) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	v := req.ConfigValue
	if !v.IsNull() && !v.IsUnknown() && (v.ValueString() == "" || strings.ContainsAny(v.ValueString(), "\"\r\n")) {
		resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", plainTextRule+". To remove the value, remove the attribute.")
	}
}
