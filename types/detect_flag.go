package types

// DetectIn represents raw detect input from external scripts/tools or collectors.
// All fields are strings to simplify transport across Redis/HTTP.
type DetectIn struct {
    RoundID    string `json:"round_id"`
    TeamID     string `json:"team_id"`
    Source     string `json:"source"`
    Content    string `json:"content"`
    Protocol   string `json:"protocol,omitempty"`
    Host       string `json:"host,omitempty"`
    ServiceKey string `json:"service_key,omitempty"` // or service_name for non-HTTP
    Path       string `json:"path,omitempty"`
    TaskID     string `json:"task_id,omitempty"`
    SeedID     string `json:"seed_id,omitempty"`
    TestMode   string `json:"test_mode,omitempty"` // "1" to enable test-mode behaviors
    Tags       string `json:"tags,omitempty"`
}

// FlagEvent is the normalized flag signal to be submitted by the submitter worker.
type FlagEvent struct {
    RoundID    string `json:"round_id"`
    TeamID     string `json:"team_id"`
    FlagValue  string `json:"flag_value"`
    FlagHash   string `json:"flag_hash"`
    Source     string `json:"source"`
    Protocol   string `json:"protocol,omitempty"`
    Host       string `json:"host,omitempty"`
    ServiceKey string `json:"service_key,omitempty"`
    Path       string `json:"path,omitempty"`
    TaskID     string `json:"task_id,omitempty"`
    SeedID     string `json:"seed_id,omitempty"`
    TestMode   string `json:"test_mode,omitempty"`
    Meta       string `json:"meta,omitempty"` // free-form JSON or compact signature
}


