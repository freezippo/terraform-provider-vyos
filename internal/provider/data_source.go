package provider

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	datasourceschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/engine"
)

const (
	defaultWait = time.Minute
	defaultPoll = 3 * time.Second
)

// dataSource reads one type of information. M is the model with the tfsdk tags of the schema.
type dataSource[M any] struct {
	name        string
	description string
	attributes  map[string]datasourceschema.Attribute
	read        func(ctx context.Context, e *engine.Engine, m *M) error // completes the computed attributes

	engine *engine.Engine
}

func (d *dataSource[M]) Metadata(_ context.Context, _ datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = d.name
}

func (d *dataSource[M]) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = datasourceschema.Schema{Description: d.description, Attributes: d.attributes}
}

func (d *dataSource[M]) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return // OpenTofu did not configure the provider at this time
	}
	e, ok := req.ProviderData.(*engine.Engine)
	if !ok {
		resp.Diagnostics.AddError("Internal error", "The provider data has an incorrect type.")
		return
	}
	d.engine = e
}

func (d *dataSource[M]) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var model M
	resp.Diagnostics.Append(req.Config.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := d.read(ctx, d.engine, &model); err != nil {
		resp.Diagnostics.AddError("Cannot read "+d.name, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

// waitFor reads again until the router has the necessary condition. The function try gives the missing condition,
// or an empty text. Without a condition (wait is false), waitFor reads one time.
func waitFor(ctx context.Context, e *engine.Engine, wait bool, timeout types.String, try func(context.Context) (missing string, err error)) error {
	if !wait {
		_, err := try(ctx)
		return err
	}
	limit := defaultWait
	if s := timeout.ValueString(); s != "" {
		limit, _ = time.ParseDuration(s) // the validator examined it
	}
	poll := e.Poll
	if poll == 0 {
		poll = defaultPoll
	}
	limited, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	last := errors.New("the router did not answer")
	for {
		missing, err := try(limited)
		switch {
		case err == nil && missing == "":
			return nil
		case limited.Err() != nil: // the time limit stopped the request, thus the result before it is more useful
		case err == nil:
			last = errors.New(missing)
		case permanent(err):
			return err
		default:
			last = err
		}
		select {
		case <-limited.Done():
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return fmt.Errorf("the condition was not true after %s: %w", limit, last)
		case <-time.After(poll):
		}
	}
}

// permanent tells if a repeated request cannot help.
func permanent(err error) bool {
	var certificate *tls.CertificateVerificationError
	var api *client.APIError
	return errors.Is(err, client.ErrKey) || errors.As(err, &certificate) || errors.Is(err, errFormat) ||
		errors.As(err, &api) && strings.Contains(api.Message, "Invalid command")
}

// errFormat tells that VyOS changed the format of an output.
var errFormat = errors.New("the provider does not know the format of the output. Possibly it does not support this VyOS version")

func timeoutAttribute(condition string) datasourceschema.StringAttribute {
	return datasourceschema.StringAttribute{
		Optional: true, Validators: []validator.String{duration{}},
		Description: "Time limit of " + condition + ", for example 90s or 5m. After this time, the data source gives an error. Default: 60s.",
	}
}

type duration struct{}

const durationRule = "The value must be a time, for example 90s or 5m"

func (duration) Description(context.Context) string         { return durationRule }
func (duration) MarkdownDescription(context.Context) string { return durationRule }

func (duration) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if d, err := time.ParseDuration(req.ConfigValue.ValueString()); err != nil || d <= 0 {
		resp.Diagnostics.AddAttributeError(req.Path, "Incorrect value", durationRule+".")
	}
}

// These functions make the computed attributes.

func computedString(description string) datasourceschema.StringAttribute {
	return datasourceschema.StringAttribute{Computed: true, Description: description}
}

func computedInt(description string) datasourceschema.Int64Attribute {
	return datasourceschema.Int64Attribute{Computed: true, Description: description}
}

func computedBool(description string) datasourceschema.BoolAttribute {
	return datasourceschema.BoolAttribute{Computed: true, Description: description}
}

func computedStrings(description string) datasourceschema.ListAttribute {
	return datasourceschema.ListAttribute{Computed: true, ElementType: types.StringType, Description: description}
}

func computedMap(description string, attributes map[string]datasourceschema.Attribute) datasourceschema.MapNestedAttribute {
	return datasourceschema.MapNestedAttribute{
		Computed: true, Description: description, NestedObject: datasourceschema.NestedAttributeObject{Attributes: attributes},
	}
}
