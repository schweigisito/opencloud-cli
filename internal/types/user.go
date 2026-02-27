package types

import "time"

// PasswordProfile contains password settings for a user.
type PasswordProfile struct {
	ForceChangePasswordNextSignIn bool   `json:"forceChangePasswordNextSignIn,omitempty"`
	Password                      string `json:"password,omitempty"`
}

// ObjectIdentity represents an identity used to sign in to a user account.
type ObjectIdentity struct {
	Issuer           string `json:"issuer,omitempty"`
	IssuerAssignedID string `json:"issuerAssignedId,omitempty"`
}

// SignInActivity provides the last successful sign-in attempt for a user.
type SignInActivity struct {
	LastSuccessfulSignInDateTime *time.Time `json:"lastSuccessfulSignInDateTime,omitempty"`
}

// AppRoleAssignment represents a role assignment for a user.
type AppRoleAssignment struct {
	ID                  string     `json:"id,omitempty"`
	DeletedDateTime     *time.Time `json:"deletedDateTime,omitempty"`
	AppRoleID           string     `json:"appRoleId"`
	CreatedDateTime     *time.Time `json:"createdDateTime,omitempty"`
	PrincipalDisplayName string    `json:"principalDisplayName,omitempty"`
	PrincipalID         string     `json:"principalId"`
	PrincipalType       string     `json:"principalType,omitempty"`
	ResourceDisplayName string     `json:"resourceDisplayName,omitempty"`
	ResourceID          string     `json:"resourceId"`
}

// User represents an OpenCloud user.
type User struct {
	ID                       string              `json:"id,omitempty"`
	AccountEnabled           *bool               `json:"accountEnabled,omitempty"`
	AppRoleAssignments       []AppRoleAssignment `json:"appRoleAssignments,omitempty"`
	DisplayName              string              `json:"displayName,omitempty"`
	GivenName                string              `json:"givenName,omitempty"`
	Identities               []ObjectIdentity    `json:"identities,omitempty"`
	Mail                     string              `json:"mail,omitempty"`
	MemberOf                 []Group             `json:"memberOf,omitempty"`
	OnPremisesSamAccountName string              `json:"onPremisesSamAccountName,omitempty"`
	PasswordProfile          *PasswordProfile    `json:"passwordProfile,omitempty"`
	PreferredLanguage        string              `json:"preferredLanguage,omitempty"`
	SignInActivity           *SignInActivity      `json:"signInActivity,omitempty"`
	Surname                  string              `json:"surname,omitempty"`
	UserType                 string              `json:"userType,omitempty"`
}

// Group is a minimal group representation used in memberOf.
type Group struct {
	ID          string `json:"id,omitempty"`
	DisplayName string `json:"displayName,omitempty"`
}

// UserList is the collection response for listing users.
type UserList struct {
	Value         []User `json:"value"`
	ODataNextLink string `json:"@odata.nextLink,omitempty"`
}

// AppRoleAssignmentList is the collection response for listing role assignments.
type AppRoleAssignmentList struct {
	Value         []AppRoleAssignment `json:"value"`
	ODataNextLink string              `json:"@odata.nextLink,omitempty"`
}

// ExportPersonalDataRequest is the request body for exporting personal data.
type ExportPersonalDataRequest struct {
	StorageLocation string `json:"storageLocation,omitempty"`
}

// ODataError represents an OData error response.
type ODataError struct {
	Error ODataErrorBody `json:"error"`
}

// ODataErrorBody contains the error details.
type ODataErrorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
