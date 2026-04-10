package user

// InMemoryUser is a simple in-memory implementation of UserInterface
// This is useful for testing and simple use cases where users are stored in memory
type InMemoryUser struct {
	Username              string
	EncodedCredentials    string
	Roles                 []string
	Organisation          string // The organisation this user belongs to
	Enabled               bool
	AccountNonExpired     bool
	AccountNonLocked      bool
	CredentialsNonExpired bool
}

// NewInMemoryUser creates a new in-memory user with default values
// By default, the user is enabled with no expiration or locking
func NewInMemoryUser(username, encodedCredentials string, roles []string) *InMemoryUser {
	return &InMemoryUser{
		Username:              username,
		EncodedCredentials:    encodedCredentials,
		Roles:                 roles,
		Enabled:               true,
		AccountNonExpired:     true,
		AccountNonLocked:      true,
		CredentialsNonExpired: true,
	}
}

// GetUserIdentifier returns the username
func (u *InMemoryUser) GetUserIdentifier() string {
	return u.Username
}

// GetRoles returns the list of roles assigned to the user
func (u *InMemoryUser) GetRoles() []string {
	return u.Roles
}

// GetOrganisation returns the organisation this user belongs to
func (u *InMemoryUser) GetOrganisation() string {
	return u.Organisation
}

// GetEncodedCredentials returns the encoded credentials (token, hashed password, etc.)
func (u *InMemoryUser) GetEncodedCredentials() string {
	return u.EncodedCredentials
}

// IsEnabled returns true if the user is enabled
func (u *InMemoryUser) IsEnabled() bool {
	return u.Enabled
}

// IsAccountNonExpired returns true if the user's account is not expired
func (u *InMemoryUser) IsAccountNonExpired() bool {
	return u.AccountNonExpired
}

// IsAccountNonLocked returns true if the user's account is not locked
func (u *InMemoryUser) IsAccountNonLocked() bool {
	return u.AccountNonLocked
}

// IsCredentialsNonExpired returns true if the user's credentials are not expired
func (u *InMemoryUser) IsCredentialsNonExpired() bool {
	return u.CredentialsNonExpired
}

// EraseCredentials removes sensitive information from the user object
func (u *InMemoryUser) EraseCredentials() {
	u.EncodedCredentials = ""
}

// SetEnabled sets whether the user is enabled
func (u *InMemoryUser) SetEnabled(enabled bool) *InMemoryUser {
	u.Enabled = enabled
	return u
}

// SetAccountNonExpired sets whether the user's account is not expired
func (u *InMemoryUser) SetAccountNonExpired(accountNonExpired bool) *InMemoryUser {
	u.AccountNonExpired = accountNonExpired
	return u
}

// SetAccountNonLocked sets whether the user's account is not locked
func (u *InMemoryUser) SetAccountNonLocked(accountNonLocked bool) *InMemoryUser {
	u.AccountNonLocked = accountNonLocked
	return u
}

// SetCredentialsNonExpired sets whether the user's credentials are not expired
func (u *InMemoryUser) SetCredentialsNonExpired(credentialsNonExpired bool) *InMemoryUser {
	u.CredentialsNonExpired = credentialsNonExpired
	return u
}

// SetOrganisation sets the organisation this user belongs to
func (u *InMemoryUser) SetOrganisation(organisation string) *InMemoryUser {
	u.Organisation = organisation
	return u
}
