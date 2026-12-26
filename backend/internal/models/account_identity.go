package models

import "fmt"

// AccountType is how an account is known on the site: the label in the
// profile menu and the prefix of its NestSpace ID. It is worked out from the
// account's roles and, for a listing account, its profile type; it is never
// something a user picks for themselves.
type AccountType string

const (
	AccountClient   AccountType = "CLIENT"   // buyer or tenant: the CUSTOMER role
	AccountBroker   AccountType = "BROKER"   // listing account, profile type AGENT
	AccountOwner    AccountType = "OWNER"    // listing account, profile type OWNER
	AccountBuilder  AccountType = "BUILDER"  // listing account, profile type BUILDER
	AccountAdmin    AccountType = "ADMIN"    // the ADMIN role
	AccountEmployee AccountType = "EMPLOYEE" // the EMPLOYEE role, created by an admin
)

// Role codes. The EMPLOYEE role gives access only to the admin modules an
// administrator has assigned to that person.
const (
	RoleCodeAdmin    = "ADMIN"
	RoleCodeEmployee = "EMPLOYEE"
	RoleCodeCustomer = "CUSTOMER"
	// Owners, brokers and builders each have their own role. The role follows
	// the listing account's profile type (OWNER, AGENT, BUILDER).
	RoleCodeOwner   = "OWNER"
	RoleCodeBroker  = "BROKER"
	RoleCodeBuilder = "BUILDER"
	// RoleCodeClient is the old shared role of all three. Accounts holding it
	// are moved to their own role at startup; it is still understood so a
	// session issued before the move keeps working until it is refreshed.
	RoleCodeClient = "CLIENT"
)

// ListerRoleCodes are the roles that post property.
var ListerRoleCodes = []string{RoleCodeOwner, RoleCodeBroker, RoleCodeBuilder}

// IsListerRole reports whether code is a role that posts property, the old
// shared CLIENT role included.
func IsListerRole(code string) bool {
	switch code {
	case RoleCodeOwner, RoleCodeBroker, RoleCodeBuilder, RoleCodeClient:
		return true
	}
	return false
}

// ListerRoleFor is the role for a listing profile type.
func ListerRoleFor(p ProfileType) string {
	switch p {
	case ProfileAgent:
		return RoleCodeBroker
	case ProfileOwner:
		return RoleCodeOwner
	default:
		return RoleCodeBuilder
	}
}

// ProfileTypeForRole is the listing profile type for a lister role.
func ProfileTypeForRole(code string) ProfileType {
	switch code {
	case RoleCodeBroker:
		return ProfileAgent
	case RoleCodeOwner:
		return ProfileOwner
	default:
		return ProfileBuilder
	}
}

// accountTypeOrder is the precedence used when an account holds more than one
// type: the first one it holds is the one shown.
var accountTypeOrder = []AccountType{
	AccountAdmin, AccountEmployee, AccountBuilder, AccountBroker, AccountOwner, AccountClient,
}

var accountTypeMeta = map[AccountType]struct{ prefix, label string }{
	AccountClient:   {"CLI", "Client Account"},
	AccountBroker:   {"BRK", "Broker Account"},
	AccountOwner:    {"OWN", "Owner Account"},
	AccountBuilder:  {"BLD", "Builder Account"},
	AccountAdmin:    {"ADM", "Admin Account"},
	AccountEmployee: {"EMP", "Employee Account"},
}

// Label is the account type as shown to people ("Broker Account").
func (t AccountType) Label() string { return accountTypeMeta[t].label }

// IDFor formats the NestSpace ID for a sequence number: NS-BRK-000001.
func (t AccountType) IDFor(sequence uint) string {
	return fmt.Sprintf("NS-%s-%06d", accountTypeMeta[t].prefix, sequence)
}

// AccountTypesFor lists every account type an account holds, main one first,
// from its role codes and its listing profile type (empty if it has none).
func AccountTypesFor(roles []string, profileType ProfileType) []AccountType {
	has := map[string]bool{}
	for _, r := range roles {
		has[r] = true
	}
	held := map[AccountType]bool{
		AccountAdmin:    has[RoleCodeAdmin],
		AccountEmployee: has[RoleCodeEmployee],
		AccountClient:   has[RoleCodeCustomer],
	}
	held[AccountOwner] = has[RoleCodeOwner]
	held[AccountBroker] = has[RoleCodeBroker]
	held[AccountBuilder] = has[RoleCodeBuilder]
	// The old shared role: the profile type says which of the three it is.
	if has[RoleCodeClient] {
		switch profileType {
		case ProfileAgent:
			held[AccountBroker] = true
		case ProfileOwner:
			held[AccountOwner] = true
		default:
			held[AccountBuilder] = true
		}
	}
	var out []AccountType
	for _, t := range accountTypeOrder {
		if held[t] {
			out = append(out, t)
		}
	}
	return out
}

// AccountID is a permanent NestSpace ID. An account has one for each account
// type it has held; once issued an ID never changes and is never reused, even
// if the person's name, email, mobile or roles change.
type AccountID struct {
	BaseModel
	UserID      uint        `gorm:"not null;uniqueIndex:idx_account_ids_user_type" json:"user_id"`
	AccountType AccountType `gorm:"size:20;not null;uniqueIndex:idx_account_ids_user_type;uniqueIndex:idx_account_ids_type_seq" json:"account_type"`
	Sequence    uint        `gorm:"not null;uniqueIndex:idx_account_ids_type_seq" json:"sequence"`
	Code        string      `gorm:"size:20;not null;uniqueIndex" json:"code"`
}

// AccountIDCounter hands out the next sequence number for an account type.
// It is incremented atomically, so two sign-ups at once never share a number.
type AccountIDCounter struct {
	AccountType AccountType `gorm:"primaryKey;size:20" json:"account_type"`
	LastNumber  uint        `gorm:"not null;default:0" json:"last_number"`
}

// AdminModule is one area of the admin console that an administrator can let
// an employee use.
type AdminModule struct {
	Code  string `json:"code"`
	Label string `json:"label"`
}

// AdminModules are the areas an employee can be given. Managing employees,
// changing anyone's roles, site settings and the audit log stay with
// administrators and are not on this list.
var AdminModules = []AdminModule{
	{"dashboard", "Dashboard and analytics"},
	{"properties", "Property review and approvals"},
	{"users", "Users and listing accounts"},
	{"enquiries", "Enquiries and brochure requests"},
	{"crm", "CRM leads"},
	{"moderation", "Reports and moderation"},
	{"locations", "Cities, localities and amenities"},
	{"content", "Banners, featured and pages"},
	{"careers", "Careers"},
}

// IsAdminModule reports whether code names an assignable module.
func IsAdminModule(code string) bool {
	for _, m := range AdminModules {
		if m.Code == code {
			return true
		}
	}
	return false
}

// EmployeePermission grants one employee one admin module.
type EmployeePermission struct {
	UserID uint   `gorm:"primaryKey" json:"user_id"`
	Module string `gorm:"primaryKey;size:40" json:"module"`
}
