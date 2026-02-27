package types

// Identity represents a user, device, or application identity.
type Identity struct {
	DisplayName string `json:"displayName,omitempty"`
	ID          string `json:"id,omitempty"`
}

// IdentitySet groups application, device, and user identities.
type IdentitySet struct {
	Application *Identity `json:"application,omitempty"`
	Device      *Identity `json:"device,omitempty"`
	User        *Identity `json:"user,omitempty"`
	Group       *Identity `json:"group,omitempty"`
}

// Quota describes a drive's storage space quota.
type Quota struct {
	Deleted   int64  `json:"deleted,omitempty"`
	Remaining int64  `json:"remaining,omitempty"`
	State     string `json:"state,omitempty"`
	Total     int64  `json:"total,omitempty"`
	Used      int64  `json:"used,omitempty"`
}

// DriveSpecialItem is used to reference image or readme items on a drive.
type DriveSpecialItem struct {
	ID            string        `json:"id,omitempty"`
	SpecialFolder *SpecialFolder `json:"specialFolder,omitempty"`
}

// SpecialFolder identifies the role of a special drive item.
type SpecialFolder struct {
	Name string `json:"name,omitempty"`
}

// Drive represents an OpenCloud drive (space).
type Drive struct {
	ID                   string       `json:"id,omitempty"`
	CreatedBy            *IdentitySet `json:"createdBy,omitempty"`
	CreatedDateTime      string       `json:"createdDateTime,omitempty"`
	Description          string       `json:"description,omitempty"`
	ETag                 string       `json:"eTag,omitempty"`
	LastModifiedBy       *IdentitySet `json:"lastModifiedBy,omitempty"`
	LastModifiedDateTime string       `json:"lastModifiedDateTime,omitempty"`
	Name                 string       `json:"name,omitempty"`
	WebURL               string       `json:"webUrl,omitempty"`
	DriveType            string       `json:"driveType,omitempty"`
	DriveAlias           string       `json:"driveAlias,omitempty"`
	Owner                *IdentitySet `json:"owner,omitempty"`
	Quota                *Quota       `json:"quota,omitempty"`
}

// DriveUpdate is the request body for PATCH /drives/{id}.
// Only writable fields are included.
type DriveUpdate struct {
	Name        string              `json:"name,omitempty"`
	Description string              `json:"description,omitempty"`
	Quota       *QuotaUpdate        `json:"quota,omitempty"`
	Special     []DriveSpecialItem  `json:"special,omitempty"`
}

// QuotaUpdate contains the writable quota fields.
type QuotaUpdate struct {
	Total int64 `json:"total,omitempty"`
}

// DriveList is the collection response for listing drives.
type DriveList struct {
	Value []Drive `json:"value"`
}
