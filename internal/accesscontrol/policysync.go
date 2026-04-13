package accesscontrol

import (
	"sync"

	"github.com/casbin/casbin/v3"
	"github.com/gofiber/fiber/v2/log"
)

var PolicySyncInstance *PolicySync

// Resources and actions for the RBAC model
var (
	Resources = []string{
		"accounts", "assortment", "transactions",
		"views", "users", "roles", "statistics", "invitations",
	}
	Actions = []string{"read", "write", "delete"}
)

// DefaultTenantAdminPolicies returns all policies a tenant_admin should have
func DefaultTenantAdminPolicies(tenantID string) []Policy {
	var policies []Policy
	for _, r := range Resources {
		for _, a := range Actions {
			policies = append(policies, Policy{
				Role:     "tenant_admin",
				Domain:   tenantID,
				Resource: r,
				Action:   a,
			})
		}
	}
	return policies
}

type PolicySync struct {
	enforcer *casbin.Enforcer
	mutex    sync.RWMutex
}

// Init initializes the PolicySync instance
func Init() {
	e, err := enforcer()
	if err != nil {
		panic(err)
	}

	PolicySyncInstance = newPolicySync(e)
}

type Policy struct {
	Role     string `json:"role"`
	Domain   string `json:"domain"`
	Resource string `json:"resource"`
	Action   string `json:"action"`
}

func newPolicySync(e *casbin.Enforcer) *PolicySync {
	return &PolicySync{
		enforcer: e,
	}
}

// Enforce checks if a role has permission for a resource/action within a tenant domain
func (ps *PolicySync) Enforce(role, tenantID, resource, action string) (bool, error) {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()
	return ps.enforcer.Enforce(role, tenantID, resource, action)
}

// GetTenantPolicies retrieves all policies for a specific tenant
func (ps *PolicySync) GetTenantPolicies(tenantID string) []Policy {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()

	var policies []Policy
	// Filter by domain (position 1 in policy tuple: sub, dom, obj, act)
	p, err := ps.enforcer.GetFilteredPolicy(1, tenantID)
	if err != nil {
		return policies
	}

	for _, policy := range p {
		if len(policy) >= 4 {
			policies = append(policies, Policy{
				Role:     policy[0],
				Domain:   policy[1],
				Resource: policy[2],
				Action:   policy[3],
			})
		}
	}
	return policies
}

// GetRolePolicyInTenant retrieves policies for a specific role within a tenant
func (ps *PolicySync) GetRolePolicyInTenant(role, tenantID string) []Policy {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()

	var policies []Policy
	p, err := ps.enforcer.GetFilteredPolicy(0, role, tenantID)
	if err != nil {
		return policies
	}

	for _, policy := range p {
		if len(policy) >= 4 {
			policies = append(policies, Policy{
				Role:     policy[0],
				Domain:   policy[1],
				Resource: policy[2],
				Action:   policy[3],
			})
		}
	}
	return policies
}

// GetSubjects returns all unique role names
func (ps *PolicySync) GetSubjects() ([]string, error) {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()
	return ps.enforcer.GetAllSubjects()
}

// InitTenantPolicies seeds default policies for a new tenant.
// Creates tenant_admin policies with full access.
func (ps *PolicySync) InitTenantPolicies(tenantID string) error {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	policies := DefaultTenantAdminPolicies(tenantID)
	for _, p := range policies {
		has, err := ps.enforcer.HasPolicy(p.Role, p.Domain, p.Resource, p.Action)
		if err != nil {
			return err
		}
		if !has {
			log.Debugf("Adding tenant policy: '%s:%s:%s:%s'", p.Role, p.Domain, p.Resource, p.Action)
			if _, err := ps.enforcer.AddPolicy(p.Role, p.Domain, p.Resource, p.Action); err != nil {
				return err
			}
		}
	}
	return ps.enforcer.SavePolicy()
}

// UpdateTenantPolicies replaces all policies for a tenant
func (ps *PolicySync) UpdateTenantPolicies(tenantID string, newPolicies []Policy) error {
	ps.mutex.Lock()
	defer ps.mutex.Unlock()

	// Remove all existing policies for this tenant
	existing, err := ps.enforcer.GetFilteredPolicy(1, tenantID)
	if err != nil {
		return err
	}
	for _, p := range existing {
		if _, err := ps.enforcer.RemovePolicy(p); err != nil {
			return err
		}
	}

	// Add new policies
	for _, policy := range newPolicies {
		if _, err := ps.enforcer.AddPolicy(policy.Role, tenantID, policy.Resource, policy.Action); err != nil {
			return err
		}
	}

	return ps.enforcer.SavePolicy()
}

// GetPolicies retrieves all policies (for backward compatibility / super admin)
func (ps *PolicySync) GetPolicies() []Policy {
	ps.mutex.RLock()
	defer ps.mutex.RUnlock()

	var policies []Policy
	p, err := ps.enforcer.GetPolicy()
	if err != nil {
		return policies
	}

	for _, policy := range p {
		if len(policy) >= 4 {
			policies = append(policies, Policy{
				Role:     policy[0],
				Domain:   policy[1],
				Resource: policy[2],
				Action:   policy[3],
			})
		}
	}
	return policies
}
