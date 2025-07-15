package security

import (
	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/firewall"
)

type Security struct {
	ACL      *acl.AccessControlList
	Firewall *firewall.Firewall
}

func NewSecurity() *Security {
	return &Security{
		ACL:      acl.NewAccessControl(),
		Firewall: firewall.NewFirewall(),
	}
}
