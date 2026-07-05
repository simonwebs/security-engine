package ai

import (
	"context"
	"strings"
	"time"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityLow      Severity = "low"
	SeverityMedium   Severity = "medium"
	SeverityHigh     Severity = "high"
	SeverityCritical Severity = "critical"
)

type FindingInput struct {
	Title       string            `json:"title"`
	Severity    Severity          `json:"severity"`
	Category    string            `json:"category"`
	Description string            `json:"description"`
	Evidence    map[string]string `json:"evidence"`
}

type Remediation struct {
	Summary       string   `json:"summary"`
	Risk          string   `json:"risk"`
	FixSteps      []string `json:"fixSteps"`
	CodeHint      string   `json:"codeHint"`
	Priority      int      `json:"priority"`
	EstimatedWork string   `json:"estimatedWork"`
	GeneratedAt   string   `json:"generatedAt"`
}

type Assistant struct{}

func NewAssistant() *Assistant {
	return &Assistant{}
}

func (a *Assistant) ExplainFinding(ctx context.Context, f FindingInput) Remediation {
	_ = ctx

	category := strings.ToLower(strings.TrimSpace(f.Category))
	title := strings.ToLower(strings.TrimSpace(f.Title))

	rem := Remediation{
		Summary:       buildSummary(f),
		Risk:          buildRisk(f),
		Priority:      priority(f.Severity),
		EstimatedWork: estimateWork(f.Severity),
		GeneratedAt:   time.Now().UTC().Format(time.RFC3339),
	}

	switch {
	case strings.Contains(category, "header") || strings.Contains(title, "header"):
		rem.FixSteps = []string{
			"Add missing defensive HTTP headers at the reverse proxy or application middleware layer.",
			"Use strict Content-Security-Policy for browser protection.",
			"Enable HSTS only after HTTPS is stable in production.",
			"Retest the endpoint after deployment.",
		}
		rem.CodeHint = `router.Use(func(c *gin.Context) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("X-Frame-Options", "DENY")
	c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
	c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
	c.Next()
})`

	case strings.Contains(category, "tls"):
		rem.FixSteps = []string{
			"Force HTTPS for all production traffic.",
			"Renew certificates before expiration.",
			"Disable weak TLS versions and ciphers.",
			"Enable HSTS after certificate validation passes.",
		}
		rem.CodeHint = `server := &http.Server{
	Addr:      ":443",
	TLSConfig: &tls.Config{MinVersion: tls.VersionTLS12},
}`

	case strings.Contains(category, "jwt"):
		rem.FixSteps = []string{
			"Reject tokens using alg=none.",
			"Use a strict algorithm allowlist.",
			"Require exp, iss, aud, iat, and subject claims.",
			"Use short-lived access tokens and rotate refresh tokens.",
		}
		rem.CodeHint = `token, err := jwt.ParseWithClaims(raw, claims, keyFunc, jwt.WithValidMethods([]string{"RS256", "ES256"}))`

	case strings.Contains(category, "cors"):
		rem.FixSteps = []string{
			"Remove wildcard origins in production.",
			"Allow only trusted frontend domains.",
			"Do not combine wildcard origins with credentials.",
			"Add automated CORS regression tests.",
		}
		rem.CodeHint = `cors.Config{
	AllowOrigins:     []string{"https://yourdomain.com"},
	AllowCredentials: true,
}`

	case strings.Contains(category, "mongodb"):
		rem.FixSteps = []string{
			"Add indexes for tenantId, ownerId, status, and createdAt query patterns.",
			"Require pagination on list endpoints.",
			"Avoid unbounded find() calls.",
			"Validate all user-controlled query fields.",
		}
		rem.CodeHint = `db.Collection("items").Find(ctx, bson.M{
	"ownerId": ownerID,
}, options.Find().SetLimit(50).SetSort(bson.D{{Key: "createdAt", Value: -1}}))`

	default:
		rem.FixSteps = []string{
			"Confirm the finding with a manual defensive review.",
			"Patch the affected component.",
			"Add regression tests.",
			"Retest after deployment.",
		}
		rem.CodeHint = "Add validation, authorization checks, rate limits, logging, and automated tests around the affected code path."
	}

	return rem
}

func buildSummary(f FindingInput) string {
	if f.Title != "" {
		return "The scanner detected: " + f.Title + "."
	}
	return "The scanner detected a security or reliability issue."
}

func buildRisk(f FindingInput) string {
	switch f.Severity {
	case SeverityCritical:
		return "Critical risk. Fix immediately before production exposure."
	case SeverityHigh:
		return "High risk. Fix before release or as an urgent production patch."
	case SeverityMedium:
		return "Medium risk. Schedule remediation soon and add regression tests."
	case SeverityLow:
		return "Low risk. Fix as part of hardening."
	default:
		return "Informational finding. Review for best-practice improvement."
	}
}

func priority(sev Severity) int {
	switch sev {
	case SeverityCritical:
		return 1
	case SeverityHigh:
		return 2
	case SeverityMedium:
		return 3
	case SeverityLow:
		return 4
	default:
		return 5
	}
}

func estimateWork(sev Severity) string {
	switch sev {
	case SeverityCritical, SeverityHigh:
		return "same day"
	case SeverityMedium:
		return "1-3 days"
	case SeverityLow:
		return "1 week"
	default:
		return "when convenient"
	}
}
