package store

// Attempt captures an execution attempt against a target/service.
type Attempt struct {
    RoundID     string
    TeamID      string
    ServiceKey  string
    SeedID      string
    Family      string
    Mutator     string
    Method      string
    URLPath     string
    Status      int
    RespLen     int
    LastRespSig string
    Success     bool
    FlagExcerpt string
}

// Success records a per-round success for a target/service.
type Success struct {
    RoundID    string
    TeamID     string
    ServiceKey string
    URLPath    string
    Family     string
    SeedID     string
    Mutator    string
    FlagHash   string
}


