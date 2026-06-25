// Package listbychannel is the "list templates by scope AND channel" use-case
// behind GET /api/v1/templates/by-channel. It is the channel-aware sibling of the
// legacy list flow: where GET /api/v1/templates returns only email/legacy rows,
// this returns the templates for one explicit channel (email | sms | rcs). The
// pure logic depends only on the template feature contracts.
package listbychannel

import (
	"context"

	"email-service-app/business/template/_shared/contracts"
)

// UseCase wires the ports the by-channel list flow needs. Constructed once at
// boot and reused per request.
type UseCase struct {
	Repo contracts.TemplateRepo
}

// Execute returns the templates visible for the (user, scope) pair, filtered to
// the requested channel.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	ts, err := uc.Repo.ListByScopeChannel(ctx, in.UserID, in.Scope, in.Channel)
	if err != nil {
		return Output{}, err
	}
	return Output{Templates: ts}, nil
}
