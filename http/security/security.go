package security

import (
	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/firewall"
	"go.uber.org/zap"
)

type Security struct {
	ACL      *acl.AccessControlList
	Firewall *firewall.Firewall
}

func NewSecurity(logger *zap.Logger) *Security {
	return &Security{
		ACL:      acl.NewAccessControl(logger),
		Firewall: firewall.NewFirewall(logger),
	}
}
