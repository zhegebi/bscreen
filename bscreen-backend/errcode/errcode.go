// Package errcode defines the error codes returned to the frontend.
//
// The code is a stable, machine-readable identifier that the frontend uses to
// distinguish error types. The message is human-readable text shown to users.
// Keeping them separate means messages can change without breaking clients.
package errcode

const (
	// InvalidParams indicates the request parameters are invalid, for example
	// an empty or malformed username or password.
	InvalidParams = "invalid_params"

	// InvalidCredentials indicates the username or password is wrong. It is used
	// for both "user not found" and "wrong password" so that the response does
	// not reveal whether a username is registered.
	InvalidCredentials = "invalid_credentials"

	// UsernameTaken indicates the username is already registered.
	UsernameTaken = "username_taken"

	// Unauthorized indicates the request is missing a valid token, or the token
	// has expired.
	Unauthorized = "unauthorized"

	// Internal indicates an unexpected server-side error, such as a database failure.
	Internal = "internal_error"
)
