package engine

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/freezippo/terraform-provider-vyos/internal/client"
	"github.com/freezippo/terraform-provider-vyos/internal/schema"
)

const (
	defaultSettle = 60 * time.Second
	defaultPoll   = 2 * time.Second
	saveAttempts  = 3

	confirmRequest  = 15 * time.Second // time limit of one confirm request
	confirmRecovery = 5 * time.Minute  // time for the reboot, if VyOS restores the configuration with a reboot
	confirmIdle     = 3                // number of answers without a timer that show that there is no timer
)

// ErrExists tells that a create operation found an existing path.
var ErrExists = errors.New("the path exists on the router")

// ErrReverted tells that VyOS restored the old configuration.
var ErrReverted = errors.New("after the commit, the provider could not connect to the router again. " +
	"VyOS restored the old configuration")

// ErrUnconfirmed tells that the provider could not confirm the commit, and does not know the result.
var ErrUnconfirmed = errors.New("after the commit, the provider could not connect to the router again. " +
	"VyOS restores the old configuration when the time of confirm_minutes is over")

// Engine does the read and write sequences for one router.
type Engine struct {
	Client *client.Client
	Save   bool
	Settle time.Duration // time limit to find the result of an uncertain write. Default: 60 s.
	Poll   time.Duration // time between two attempts. Default: 2 s.

	Confirm int           // minutes until VyOS restores the old configuration without a confirmation. 0: no confirmation.
	Minute  time.Duration // tests use a shorter minute
}

// Result is the configuration on the router after an operation.
// Managed is nil if the engine could not read the configuration. If Unknown is false, it also did not change it.
type Result struct {
	Exists    bool
	Managed   *Tree
	Unmanaged *Tree
	Unknown   bool  // the engine could not find the result of the write
	SaveError error // the commit is correct, but a restart of the router removes it
	NoTimer   bool  // the commit is correct, but VyOS did not start the timer of the confirmation

	full *Tree
}

// Create makes the path. It gives ErrExists if the path exists.
func (e *Engine) Create(ctx context.Context, def *schema.Definition, base []string, want *Tree) (Result, error) {
	defer e.Client.Lock()()
	before, err := e.Read(ctx, def, base)
	if err != nil {
		return Result{}, err
	}
	if before.Exists && !blank(def, before) {
		return Result{}, fmt.Errorf("%s: %w", strings.Join(base, " "), ErrExists)
	}
	result, err := e.change(ctx, def, base, before, want)
	if err != nil && result.Exists && blank(def, result) {
		result.Exists = false // the entry was on the router before the operation
	}
	return result, err
}

// blank tells if the entry contains only configuration that VyOS made itself, or empty nodes.
func blank(def *schema.Definition, r Result) bool {
	return def.Preset && len(r.Managed.Children)+len(r.Unmanaged.Children) == 0
}

// Update changes the managed nodes. It does not change the other nodes.
func (e *Engine) Update(ctx context.Context, def *schema.Definition, base []string, want *Tree) (Result, error) {
	defer e.Client.Lock()()
	before, err := e.Read(ctx, def, base)
	if err != nil {
		return Result{}, err
	}
	return e.change(ctx, def, base, before, want)
}

func (e *Engine) change(ctx context.Context, def *schema.Definition, base []string, before Result, want *Tree) (Result, error) {
	cmds := Diff(def, base, before.full, want)
	if len(cmds) == 0 {
		if before.Exists {
			return before, nil
		}
		cmds = []client.Command{set(base, nil)}
	}
	complete := func(r Result) bool { return r.Exists && len(differences(def, r.Managed, want)) == 0 }
	secrets := append(secretValues(def, base, want), secretValues(def, base, before.Managed)...)
	result, err := e.write(ctx, def, base, before, cmds, complete, secrets)
	if err == nil && !complete(result) {
		err = fmt.Errorf("%s: the configuration on the router is not the same as the plan after the commit: %s",
			strings.Join(base, " "), strings.Join(differences(def, result.Managed, want), ", "))
	}
	return result, err
}

// Delete removes the path, but not the paths in Keep.
func (e *Engine) Delete(ctx context.Context, def *schema.Definition, base []string) (Result, error) {
	defer e.Client.Lock()()
	before, err := e.Read(ctx, def, base)
	if err != nil {
		return Result{}, err
	}
	if !before.Exists {
		return before, nil
	}
	for _, path := range def.Exclude {
		if hasContent(before.full.Get(path...)) {
			return before, fmt.Errorf("%s: the path contains %q, which a different resource type manages. Remove it first",
				strings.Join(base, " "), strings.Join(path, " "))
		}
	}
	cmds := Remove(def, base, before.full)
	if prune, err := e.canPrune(ctx, def, base); err != nil {
		return before, err
	} else if prune {
		cmds = []client.Command{remove(base[:len(def.Prune)], nil)}
	}
	complete := func(r Result) bool { return !r.Exists || len(Remove(def, base, r.full)) == 0 }
	result, err := e.write(ctx, def, base, before, cmds, complete, secretValues(def, base, before.Managed))
	if err == nil && !complete(result) {
		err = fmt.Errorf("%s: the path stays on the router after the commit", strings.Join(base, " "))
	}
	return result, err
}

// canPrune tells if the path in Prune contains only this resource. Some VyOS services reject a commit
// that keeps the service without content.
func (e *Engine) canPrune(ctx context.Context, def *schema.Definition, base []string) (bool, error) {
	if len(def.Prune) == 0 {
		return false, nil
	}
	node, err := e.ReadRaw(ctx, base[:len(def.Prune)])
	if err != nil {
		return false, fmt.Errorf("cannot read %s: %w", strings.Join(base[:len(def.Prune)], " "), err)
	}
	for _, name := range base[len(def.Prune):] {
		if node == nil || len(node.Children) != 1 || node.Children[name] == nil {
			return false, nil
		}
		node = node.Children[name]
	}
	return true, nil
}

// Read gives the configuration of the path.
func (e *Engine) Read(ctx context.Context, def *schema.Definition, base []string) (Result, error) {
	fail := func(err error) (Result, error) {
		return Result{}, fmt.Errorf("cannot read %s: %w", strings.Join(base, " "), err)
	}
	result := Result{Managed: &Tree{}, Unmanaged: &Tree{}, full: &Tree{}}
	if def.Raw {
		node, err := e.ReadRaw(ctx, base)
		if err != nil {
			return fail(err)
		}
		if result.full = node; node != nil {
			result.Exists, result.Managed = true, node
		}
		return result, nil
	}
	exists, err := e.Client.Exists(ctx, base)
	if err != nil {
		return fail(err)
	}
	if !exists {
		return result, nil
	}
	data, err := e.Client.ShowConfig(ctx, base)
	if err != nil {
		return fail(err)
	}
	if result.full, err = FromJSON(data); err != nil {
		return fail(err)
	}
	result.Exists = true
	result.Managed, result.Unmanaged = Split(def, result.full)
	if def.Partial { // the path itself always exists
		result.Exists = len(result.Managed.Children) > 0
	}
	return result, nil
}

// ReadRaw gives the full tree of the path, or nil if the path does not exist.
func (e *Engine) ReadRaw(ctx context.Context, base []string) (*Tree, error) {
	data, err := e.Client.ShowConfig(ctx, base)
	if err != nil {
		return nil, err
	}
	// showConfig puts the content of a leaf or a tag node in a key with the name of the node. A usual node
	// can have a child with this name. Also, the result is empty for a flag and for an absent path.
	// The first item of a path is never a leaf or a tag node. Thus read it and find the path in the result.
	last := len(base) - 1
	if _, found := data[base[last]]; len(data) > 1 || len(data) == 1 && !found {
		return FromJSON(data)
	}
	if data, err = e.Client.ShowConfig(ctx, base[:1]); err != nil {
		return nil, err
	}
	top, err := FromJSON(data)
	if err != nil {
		return nil, err
	}
	return top.Get(base[1:]...), nil
}

// write sends the commands, saves the configuration and reads the path again.
// The user can cancel the operation. The engine then stops the write request, but it always reads the result.
func (e *Engine) write(ctx context.Context, def *schema.Definition, base []string, before Result,
	cmds []client.Command, complete func(Result) bool, secrets []string,
) (Result, error) {
	anyResult := func(Result) bool { return true }
	background := context.WithoutCancel(ctx)
	var err error
	if e.Confirm > 0 {
		err = e.Client.ConfigureConfirm(ctx, cmds, e.Confirm)
	} else {
		err = e.Client.Configure(ctx, cmds)
	}
	noTimer := false
	if e.Confirm > 0 && (err == nil || errors.Is(err, client.ErrUncertain)) {
		var confirmErr error
		if noTimer, confirmErr = e.confirm(ctx, def, base, complete); confirmErr != nil {
			result, readErr := e.settle(background, def, base, anyResult)
			return result, errors.Join(wrap(base, errors.Join(confirmErr, err), secrets), readErr)
		}
	}
	var api *client.APIError
	switch {
	case err == nil:
	case errors.Is(err, client.ErrUncertain):
		result, readErr := e.settle(background, def, base, complete)
		if readErr != nil || !complete(result) {
			return result, errors.Join(wrap(base, err, secrets), readErr)
		}
	case errors.As(err, &api): // VyOS can keep a part of the change
		var timerErr error
		if e.Confirm > 0 && !strings.Contains(api.Message, "Another confirm is pending") {
			timerErr = e.stopTimer(background)
		}
		result, readErr := e.settle(background, def, base, anyResult)
		return result, errors.Join(wrap(base, err, secrets), timerErr, readErr)
	default: // the request did not go to the router
		return before, wrap(base, err, secrets)
	}

	saveErr := e.save(background)
	result, err := e.settle(background, def, base, anyResult)
	result.SaveError, result.NoTimer = saveErr, noTimer
	return result, err
}

// confirm tells VyOS to keep the commit. It uses a new connection, thus it also shows that the router stays available.
// If this is not possible, it waits until VyOS restores the old configuration.
func (e *Engine) confirm(ctx context.Context, def *schema.Definition, base []string, complete func(Result) bool) (noTimer bool, err error) {
	limit := time.Duration(e.Confirm) * value(e.Minute, time.Minute)
	start, idle := time.Now().Round(0), 0 // without the monotonic clock, which stops while the computer sleeps
	for {
		pending, err := e.confirmOnce(ctx)
		switch {
		case pending:
			return false, nil
		case err == nil: // VyOS restored the configuration, or the commit is not complete, or there is no timer
			result, readErr := e.Read(context.WithoutCancel(ctx), def, base)
			if readErr != nil || !complete(result) {
				if idle = 0; readErr == nil && time.Since(start) > limit {
					return false, ErrReverted
				}
			} else if idle++; idle == confirmIdle {
				return true, nil
			}
		default:
			idle = 0
		}
		if time.Since(start) > limit+value(e.Settle, confirmRecovery) {
			return false, ErrUnconfirmed
		}
		select {
		case <-ctx.Done():
			return false, ErrUnconfirmed
		case <-time.After(value(e.Poll, defaultPoll)):
		}
	}
}

// confirmOnce sends one confirm request, also if the user canceled the operation.
func (e *Engine) confirmOnce(ctx context.Context) (pending bool, err error) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), confirmRequest)
	defer cancel()
	return e.Client.Confirm(ctx)
}

// stopTimer stops the timer after a rejected commit. VyOS starts it before the commit if it uses a reboot.
func (e *Engine) stopTimer(ctx context.Context) error {
	var err error
	for i := range saveAttempts {
		if i > 0 {
			time.Sleep(value(e.Poll, defaultPoll))
		}
		if _, err = e.confirmOnce(ctx); err == nil {
			return nil
		}
	}
	return fmt.Errorf("the provider could not stop the timer of commit-confirm. "+
		"If a timer operates, the router can start again. Run confirm on the router: %w", err)
}

// settle reads the path until the result is complete, or until the time limit.
// It gives an error only if no read operation was successful.
func (e *Engine) settle(ctx context.Context, def *schema.Definition, base []string, complete func(Result) bool) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, value(e.Settle, defaultSettle))
	defer cancel()
	last, lastErr := Result{Unknown: true}, error(nil)
	for {
		result, err := e.Read(ctx, def, base)
		if err == nil {
			last = result
			if complete(result) {
				return last, nil
			}
		} else if lastErr == nil || ctx.Err() == nil {
			lastErr = err
		}
		select {
		case <-ctx.Done():
			if last.Unknown {
				return last, lastErr
			}
			return last, nil
		case <-time.After(value(e.Poll, defaultPoll)):
		}
	}
}

func (e *Engine) save(ctx context.Context) error {
	if !e.Save {
		return nil
	}
	var err error
	for i := range saveAttempts {
		if i > 0 {
			time.Sleep(value(e.Poll, defaultPoll))
		}
		if err = e.Client.Save(ctx); err == nil {
			return nil
		}
	}
	return err
}

func value(d, standard time.Duration) time.Duration {
	if d <= 0 {
		return standard
	}
	return d
}

func secretValues(def *schema.Definition, base []string, t *Tree) []string {
	if def.Raw {
		return rawSecrets(base[len(base)-1], t)
	}
	return sensitive(def.Attributes, t)
}

func sensitive(attributes map[string]*schema.Attribute, t *Tree) []string {
	var result []string
	for _, a := range attributes {
		node := t.Get(a.Node...)
		if a.Kind == schema.Map {
			for _, name := range node.names() {
				result = append(result, sensitive(a.Children, node.Children[name])...)
			}
			continue
		}
		result = append(result, sensitive(a.Children, node)...)
		if a.Sensitive && node != nil {
			result = append(result, node.Values...)
		}
	}
	return result
}

// wrap adds the path to the error and removes the sensitive values from the VyOS message.
func wrap(base []string, err error, secrets []string) error {
	var api *client.APIError
	if errors.As(err, &api) {
		message := api.Message
		for _, secret := range secrets {
			if secret != "" {
				message = strings.ReplaceAll(message, secret, "***")
			}
		}
		err = &client.APIError{Status: api.Status, Message: message}
	}
	return fmt.Errorf("%s: %w", strings.Join(base, " "), err)
}
