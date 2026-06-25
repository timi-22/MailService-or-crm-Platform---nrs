package ssoinitiate

// Output carries the URL the transport should redirect the browser to (either
// the WSO2 authorise URL or, in dev mode, our own callback).
type Output struct {
	RedirectURL string
}
