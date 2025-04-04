package internal

// NotForPublicUse is a marker type that an API is for internal use only.
// It does not perfectly prevent usage of that API, but helps to restrict usage.
type NotForPublicUse struct{}

// AllowInternalUse is passed from the caller that can have access
// to internal functionality.
var AllowInternalUse NotForPublicUse
