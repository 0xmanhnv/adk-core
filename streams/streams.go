package streams

// Canonical stream and group names shared across repos

const (
    // Core data flows
    StreamDetectIn    = "adk.detect.in"
    StreamFlagEvents  = "adk.flag.events"
    StreamReportQueue = "adk.report.queue"

    // HTTP/Web pipeline (optional in enterprise)
    StreamRaw          = "adk.raw"
    StreamNorm         = "adk.norm"
    StreamClf          = "adk.clf"
    StreamSeed         = "adk.seed"
    StreamMutReq       = "adk.mut.req"
    StreamReplayQueue  = "adk.replay.queue"
    StreamReplayResult = "adk.replay.results"
    StreamReplayDLQ    = "adk.replay.dlq"
    StreamReplayDLQCold = "adk.replay.dlq.cold"
)

const (
    GroupDetect  = "detect"
    GroupSubmit  = "submit"
    GroupReport  = "report"

    GroupNormalize = "normalize"
    GroupClassify  = "classify"
    GroupGuard     = "guard"
    GroupMutate    = "mutate"
    GroupReplay    = "replay"
    GroupResult    = "result"
)


