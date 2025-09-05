package keys

import (
	"fmt"
	"net/url"
	"strings"
)

// ServiceStopKey returns the service-level stop key for a combo in a round.
// For enterprise scenarios you can pass service as "host|service_name".
func ServiceStopKey(roundID, teamID, service string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	return fmt.Sprintf("adk:stop:%s:%s:%s", roundID, teamID, service)
}

// AbsoluteHTTPStopKey builds stop key based on method+path+sorted_query for HTTP.
func AbsoluteHTTPStopKey(roundID, teamID, method, path, rawQuery string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	m := strings.ToUpper(method)
	q := rawQuery
	if q != "" {
		if v, err := url.ParseQuery(rawQuery); err == nil {
			q = v.Encode()
		}
	}
	return fmt.Sprintf("adk:stopabs:%s:%s:%s|%s|%s", roundID, teamID, m, path, q)
}

// Circuit breaker keys per {team,service} (or {team,host|service_name})
func CBErrorKey(team, service string) string { return fmt.Sprintf("adk:cb:err:%s:%s", team, service) }
func CBOpenKey(team, service string) string  { return fmt.Sprintf("adk:cb:open:%s:%s", team, service) }

// Dedupe flag per round
func FlagDedupeKey(roundID, hash8 string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	return fmt.Sprintf("adk:flag:dedupe:%s:%s", roundID, hash8)
}

// Planner/Replay quotas and caps
func CapSetKey(roundID, teamID, service, payloadSet string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	return fmt.Sprintf("adk:capset:%s:%s:%s:%s", roundID, teamID, service, payloadSet)
}

func CapKey(roundID, teamID, service string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	return fmt.Sprintf("adk:cap:%s:%s:%s", roundID, teamID, service)
}

func QuotaKey(roundID, teamID, service string) string {
	if strings.TrimSpace(roundID) == "" {
		roundID = "_"
	}
	return fmt.Sprintf("adk:quota:%s:%s:%s", roundID, teamID, service)
}

// Warm-inject and seen windows
func WarmDoneKey(roundID string) string { return "adk:warm:done:" + roundID }
func WarmServiceKey(roundID, teamID, service string) string {
	return fmt.Sprintf("adk:warm:svc:%s:%s:%s", roundID, teamID, service)
}
func SeenWindowKey(roundID, key string) string { return fmt.Sprintf("adk:seenwin:%s:%s", roundID, key) }

// Kill switch
func KillKey() string { return "adk:kill" }

// Reporting
func ReportSentKey(roundID string) string   { return "adk:report:sent:" + roundID }
func ReportQueuedKey(roundID string) string { return "adk:report:queued:" + roundID }
func ReportRemainKey(roundID string) string { return "adk:report:remain:" + roundID }

// Seeding
func SeedDoneKey(roundID string) string { return "adk:seed:done:" + roundID }
