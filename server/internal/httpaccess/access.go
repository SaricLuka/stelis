// Package httpaccess provides reusable Huma route access options.
package httpaccess

import (
	"slices"

	"github.com/danielgtaylor/huma/v2"
)

const rolesKey = "allowedRoles"

// Public allows requests without a session.
func Public(operation *huma.Operation) {
	operation.Security = []map[string][]string{}
	delete(operation.Metadata, rolesKey)
}

// User requires a session belonging to a user or admin.
func User(operation *huma.Operation) {
	setRoles(operation, "user", "admin")
}

// Admin requires a session belonging to an admin.
func Admin(operation *huma.Operation) {
	setRoles(operation, "admin")
}

func setRoles(operation *huma.Operation, roles ...string) {
	operation.Security = []map[string][]string{{"session": {}}}
	if operation.Metadata == nil {
		operation.Metadata = map[string]any{}
	}
	operation.Metadata[rolesKey] = roles
}

// AllowsRole reports whether the role satisfies the operation's access option.
// Operations without a role restriction accept any authenticated role.
func AllowsRole(operation *huma.Operation, role string) bool {
	roles, restricted := operation.Metadata[rolesKey].([]string)
	return !restricted || slices.Contains(roles, role)
}
