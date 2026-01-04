package security

import (
	"sort"

	"github.com/endor42/common-go/http/security/acl"
	"github.com/endor42/common-go/http/security/firewall"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type Security struct {
	ACL       *acl.AccessControlList
	Firewalls []*firewall.Firewall
	Logger    *zap.Logger
}

func NewSecurity(logger *zap.Logger) *Security {
	return &Security{
		ACL:       acl.NewAccessControl(logger),
		Firewalls: []*firewall.Firewall{},
		Logger:    logger,
	}
}

// RegisterFirewall registers an existing firewall instance with the Security
// This allows you to create and configure a firewall before adding it to Security
func (s *Security) RegisterFirewall(fw *firewall.Firewall) {
	s.Firewalls = append(s.Firewalls, fw)
	s.Logger.Sugar().Infow("Registered firewall",
		zap.String("name", fw.Name),
		zap.Int("weight", fw.Weight),
		zap.String("pattern", fw.Pattern))
}

// AddFirewall adds a firewall with default weight (0)
func (s *Security) AddFirewall(name string) *firewall.Firewall {
	fw := firewall.NewFirewall(name, s.Logger)
	s.Firewalls = append(s.Firewalls, fw)
	s.Logger.Sugar().Infow("Added firewall", zap.String("name", name), zap.Int("weight", firewall.DefaultWeight))
	return fw
}

// AddFirewallWithWeight adds a firewall with a specific weight
// Lower weights execute first (can be negative for high priority)
func (s *Security) AddFirewallWithWeight(name string, weight int) *firewall.Firewall {
	fw := firewall.NewFirewallWithWeight(name, weight, s.Logger)
	s.Firewalls = append(s.Firewalls, fw)
	s.Logger.Sugar().Infow("Added firewall with weight", zap.String("name", name), zap.Int("weight", weight))
	return fw
}

// AddFirewallWithPattern adds a firewall with a pattern and default weight (0)
func (s *Security) AddFirewallWithPattern(name string, pattern string) (*firewall.Firewall, error) {
	fw, err := firewall.NewFirewallWithPattern(name, pattern, s.Logger)
	if err != nil {
		return nil, err
	}
	s.Firewalls = append(s.Firewalls, fw)
	s.Logger.Sugar().Infow("Added firewall with pattern",
		zap.String("name", name),
		zap.Int("weight", firewall.DefaultWeight),
		zap.String("pattern", pattern))
	return fw, nil
}

// AddFirewallWithWeightAndPattern adds a firewall with both weight and pattern
func (s *Security) AddFirewallWithWeightAndPattern(name string, weight int, pattern string) (*firewall.Firewall, error) {
	fw, err := firewall.NewFirewallWithWeightAndPattern(name, weight, pattern, s.Logger)
	if err != nil {
		return nil, err
	}
	s.Firewalls = append(s.Firewalls, fw)
	s.Logger.Sugar().Infow("Added firewall with weight and pattern",
		zap.String("name", name),
		zap.Int("weight", weight),
		zap.String("pattern", pattern))
	return fw, nil
}

// GetSortedFirewalls returns firewalls sorted by weight (ascending)
// Lower weights execute first
func (s *Security) GetSortedFirewalls() []*firewall.Firewall {
	sorted := make([]*firewall.Firewall, len(s.Firewalls))
	copy(sorted, s.Firewalls)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Weight < sorted[j].Weight
	})

	return sorted
}

// ApplyFirewalls returns a single middleware that selects and applies one firewall per request
// The firewall selection is based on pattern matching, with the first matching firewall winning
// If no pattern matches, the first catch-all firewall (empty pattern) is used
func (s *Security) ApplyFirewalls() gin.HandlerFunc {
	return func(c *gin.Context) {
		path := c.Request.URL.Path

		// Sort firewalls by weight first
		sorted := s.GetSortedFirewalls()

		// Find the first matching firewall (first match wins)
		// Also track the first catch-all firewall as fallback
		var selectedFirewall *firewall.Firewall
		var firstCatchAll *firewall.Firewall

		for _, fw := range sorted {
			// Track first catch-all firewall (empty pattern)
			if fw.Pattern == "" && firstCatchAll == nil {
				firstCatchAll = fw
			}

			// Check if this firewall matches the path
			if fw.Pattern != "" && fw.MatchesPath(path) {
				// First match wins
				selectedFirewall = fw
				break
			}
		}

		// If no specific pattern matched, use the first catch-all
		if selectedFirewall == nil && firstCatchAll != nil {
			selectedFirewall = firstCatchAll
		}

		if selectedFirewall != nil {
			// Store the selected firewall in context
			c.Set(firewall.SelectedFirewallKey, selectedFirewall)

			s.Logger.Sugar().Infow("Selected firewall for request",
				zap.String("firewall", selectedFirewall.Name),
				zap.Int("weight", selectedFirewall.Weight),
				zap.String("pattern", selectedFirewall.Pattern),
				zap.String("path", path))

			// Apply the selected firewall
			selectedFirewall.ApplyFirewall()(c)
		} else {
			s.Logger.Sugar().Debugw("No firewall matched for request", zap.String("path", path))
			c.Next()
		}
	}
}
