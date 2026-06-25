package messages

import "errors"

// ErrMissingCampaign — campaign_id was not supplied. The HTTP adapter maps it to
// a 400; the use-case refuses to list without a campaign scope. 400.
var ErrMissingCampaign = errors.New("campaign_id is required")
