package keys

import (
    "fmt"
    "net/url"
    "strings"
)

// ServiceStopKey returns the service-level stop key for a combo in a round.
// For enterprise scenarios you can pass service as "host|service_name".
func ServiceStopKey(roundID, teamID, service string) string {
    if strings.TrimSpace(roundID) == "" { roundID = "_" }
    return fmt.Sprintf("adk:stop:%s:%s:%s", roundID, teamID, service)
}

// AbsoluteHTTPStopKey builds stop key based on method+path+sorted_query for HTTP.
func AbsoluteHTTPStopKey(roundID, teamID, method, path, rawQuery string) string {
    if strings.TrimSpace(roundID) == "" { roundID = "_" }
    m := strings.ToUpper(method)
    q := rawQuery
    if q != "" {
        if v, err := url.ParseQuery(rawQuery); err == nil { q = v.Encode() }
    }
    return fmt.Sprintf("adk:stopabs:%s:%s:%s|%s|%s", roundID, teamID, m, path, q)
}

// Circuit breaker keys per {team,service} (or {team,host|service_name})
func CBErrorKey(team, service string) string { return fmt.Sprintf("adk:cb:err:%s:%s", team, service) }
func CBOpenKey(team, service string) string  { return fmt.Sprintf("adk:cb:open:%s:%s", team, service) }

// Dedupe flag per round
func FlagDedupeKey(roundID, hash8 string) string {
    if strings.TrimSpace(roundID) == "" { roundID = "_" }
    return fmt.Sprintf("adk:flag:dedupe:%s:%s", roundID, hash8)
}


