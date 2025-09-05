package flag

import (
    "bytes"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "net/http"
    "net/url"
    "os"
    "strconv"
    "strings"
    "time"

    yaml "gopkg.in/yaml.v3"
)

type Submitter struct {
    client       *http.Client
    method       string
    endpoint     string
    mode         string // get|post-form|post-json|post-raw
    flagParam    string
    token        string
    tokenParam   string
    tokenHeader  string
    headers      http.Header
    contentType  string
    bodyTemplate string // for post-raw
    queryKV      map[string]string
    formKV       map[string]string
    jsonKV       map[string]any
    placeholderFlag string
    retries      int
    retryDelay   time.Duration
}

type submitterConfig struct {
    Base            string         `yaml:"base"`
    URL             string         `yaml:"url"`
    Path            string         `yaml:"path"`
    Method          string         `yaml:"method"`
    Mode            string         `yaml:"mode"`
    FlagParam       string         `yaml:"flag_param"`
    Token           string         `yaml:"token"`
    TokenParam      string         `yaml:"token_param"`
    TokenHeader     string         `yaml:"token_header"`
    ExtraHeaders    map[string]any `yaml:"extra_headers"`
    ContentType     string         `yaml:"content_type"`
    BodyTemplate    string         `yaml:"body_template"`
    PlaceholderFlag string         `yaml:"placeholder_flag"`
    Query           map[string]any `yaml:"query"`
    Form            map[string]any `yaml:"form"`
    JSON            map[string]any `yaml:"json"`
}

func NewSubmitter(endpoint string, client *http.Client) (*Submitter, error) {
    trimmed := strings.TrimRight(endpoint, "/")
    if trimmed == "" { return nil, errors.New("submitter endpoint is empty") }
    if client == nil { client = &http.Client{Timeout: 5 * time.Second} }
    return &Submitter{
        client:      client,
        method:      http.MethodGet,
        endpoint:    trimmed,
        mode:        "get",
        flagParam:   "flag",
        tokenParam:  "token",
        headers:     http.Header{},
        contentType: "",
        placeholderFlag: "{flag}",
    }, nil
}

func NewFromEnv() (*Submitter, error) {
    var cfg submitterConfig
    if y := strings.TrimSpace(os.Getenv("ADK_SUBMIT_CONFIG")); y != "" {
        if b, err := os.ReadFile(y); err == nil { _ = yaml.Unmarshal(b, &cfg) } else { _ = yaml.Unmarshal([]byte(y), &cfg) }
    }
    base := getenv("ADK_SUBMIT_BASE", defaultIfEmpty(cfg.Base, "http://127.0.0.1:8080"))
    urlOverride := os.Getenv("ADK_SUBMIT_URL")
    path := getenv("ADK_SUBMIT_PATH", defaultIfEmpty(cfg.Path, "/flag"))
    endpoint := strings.TrimRight(base, "/") + path
    if strings.TrimSpace(cfg.URL) != "" { endpoint = cfg.URL }
    if strings.TrimSpace(urlOverride) != "" { endpoint = urlOverride }
    timeout := 5 * time.Second
    if ms := os.Getenv("ADK_HTTP_TIMEOUT_MS"); ms != "" { if v, err := time.ParseDuration(ms+"ms"); err == nil { timeout = v } }
    s, err := NewSubmitter(endpoint, &http.Client{Timeout: timeout})
    if err != nil { return nil, err }

    s.method = strings.ToUpper(firstNonEmpty(getenv("ADK_SUBMIT_METHOD", ""), defaultIfEmpty(cfg.Method, "GET")))
    s.mode = strings.ToLower(firstNonEmpty(getenv("ADK_SUBMIT_MODE", ""), defaultIfEmpty(cfg.Mode, "get")))
    if v := strings.TrimSpace(os.Getenv("ADK_SUBMIT_FLAG_PARAM")); v != "" { s.flagParam = v } else { s.flagParam = defaultIfEmpty(cfg.FlagParam, "flag") }
    if s.flagParam == "-" { s.flagParam = "" }
    s.token = firstNonEmpty(os.Getenv("ADK_SUBMIT_TOKEN"), cfg.Token)
    if v := strings.TrimSpace(os.Getenv("ADK_SUBMIT_TOKEN_PARAM")); v != "" { s.tokenParam = v } else { s.tokenParam = defaultIfEmpty(cfg.TokenParam, "token") }
    s.tokenHeader = firstNonEmpty(os.Getenv("ADK_SUBMIT_TOKEN_HEADER"), cfg.TokenHeader)
    s.contentType = firstNonEmpty(os.Getenv("ADK_SUBMIT_CONTENT_TYPE"), cfg.ContentType)
    s.bodyTemplate = firstNonEmpty(os.Getenv("ADK_SUBMIT_BODY_TEMPLATE"), cfg.BodyTemplate)
    s.placeholderFlag = firstNonEmpty(os.Getenv("ADK_SUBMIT_PLACEHOLDER_FLAG"), defaultIfEmpty(cfg.PlaceholderFlag, "{flag}"))
    if len(cfg.ExtraHeaders) > 0 { if s.headers == nil { s.headers = http.Header{} }; addHeadersFromLooseMap(s.headers, cfg.ExtraHeaders) }
    if hs := os.Getenv("ADK_SUBMIT_EXTRA_HEADERS"); strings.TrimSpace(hs) != "" { var m map[string]any; if json.Unmarshal([]byte(hs), &m) == nil { if s.headers == nil { s.headers = http.Header{} }; addHeadersFromLooseMap(s.headers, m) } }
    if s.token != "" && s.tokenHeader != "" { if s.headers == nil { s.headers = http.Header{} }; s.headers.Set(s.tokenHeader, s.token) }
    if cfg.Query != nil { s.queryKV = toStringMap(cfg.Query) }
    if cfg.Form != nil { s.formKV = toStringMap(cfg.Form) }
    if cfg.JSON != nil { s.jsonKV = cfg.JSON }
    if qs := os.Getenv("ADK_SUBMIT_QUERY_JSON"); strings.TrimSpace(qs) != "" { var m map[string]any; if json.Unmarshal([]byte(qs), &m) == nil { s.queryKV = toStringMap(m) } }
    if fs := os.Getenv("ADK_SUBMIT_FORM_JSON"); strings.TrimSpace(fs) != "" { var m map[string]any; if json.Unmarshal([]byte(fs), &m) == nil { s.formKV = toStringMap(m) } }
    if js := os.Getenv("ADK_SUBMIT_BODY_JSON"); strings.TrimSpace(js) != "" { var m map[string]any; if json.Unmarshal([]byte(js), &m) == nil { s.jsonKV = m } }
    s.retries = 0
    if v := os.Getenv("ADK_SUBMIT_RETRIES"); strings.TrimSpace(v) != "" { if n, err := strconv.Atoi(v); err == nil { s.retries = n } }
    s.retryDelay = 300 * time.Millisecond
    if v := os.Getenv("ADK_SUBMIT_RETRY_DELAY_MS"); strings.TrimSpace(v) != "" { if d, err := time.ParseDuration(v+"ms"); err == nil { s.retryDelay = d } }
    return s, nil
}

func (s *Submitter) buildRequest(ctx context.Context, flagValue string) (*http.Request, error) {
    var req *http.Request
    var err error
    switch s.mode {
    case "get":
        u, _ := url.Parse(s.endpoint)
        q := u.Query()
        for k, v := range s.queryKV { q.Set(k, substitutePlaceholders(v, flagValue, s.token, s.placeholderFlag)) }
        if s.flagParam != "" { q.Set(s.flagParam, flagValue) }
        if s.token != "" && s.tokenHeader == "" { q.Set(s.tokenParam, s.token) }
        u.RawQuery = q.Encode()
        req, err = http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
    case "post-form":
        form := url.Values{}
        for k, v := range s.formKV { form.Set(k, substitutePlaceholders(v, flagValue, s.token, s.placeholderFlag)) }
        if s.flagParam != "" { form.Set(s.flagParam, flagValue) }
        if s.token != "" && s.tokenHeader == "" { form.Set(s.tokenParam, s.token) }
        req, err = http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader([]byte(form.Encode())))
        if s.contentType == "" { s.contentType = "application/x-www-form-urlencoded" }
    case "post-json":
        payload := map[string]any{}
        if len(s.jsonKV) > 0 { payload = deepSubstitute(s.jsonKV, flagValue, s.token, s.placeholderFlag) }
        if s.flagParam != "" { payload[s.flagParam] = flagValue }
        if s.token != "" && s.tokenHeader == "" { payload[s.tokenParam] = s.token }
        b, _ := json.Marshal(payload)
        req, err = http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(b))
        if s.contentType == "" { s.contentType = "application/json" }
    case "post-raw":
        tmpl := s.bodyTemplate
        if tmpl == "" { tmpl = "{flag}" }
        body := substitutePlaceholders(tmpl, flagValue, s.token, s.placeholderFlag)
        req, err = http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader([]byte(body)))
        if s.contentType == "" { s.contentType = "text/plain" }
    default:
        u := strings.TrimRight(s.endpoint, "/") + "?" + url.Values{s.flagParam: []string{flagValue}}.Encode()
        req, err = http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
    }
    if err != nil { return nil, err }
    if s.method != "" && req.Method != s.method { req.Method = s.method }
    for k, vals := range s.headers { for _, v := range vals { req.Header.Add(k, v) } }
    if s.contentType != "" && req.Header.Get("Content-Type") == "" { req.Header.Set("Content-Type", s.contentType) }
    return req, nil
}

func (s *Submitter) Submit(ctx context.Context, flagValue string) (bool, int, error) {
    attempts := s.retries + 1
    var lastErr error
    for i := 0; i < attempts; i++ {
        req, err := s.buildRequest(ctx, flagValue)
        if err != nil { return false, 0, err }
        resp, err := s.client.Do(req)
        if err != nil { lastErr = err; if i < attempts-1 { time.Sleep(s.retryDelay) }; continue }
        defer resp.Body.Close()
        ok := resp.StatusCode >= 200 && resp.StatusCode < 300
        return ok, resp.StatusCode, nil
    }
    return false, 0, lastErr
}

// helpers
func getenv(k, def string) string { if v := os.Getenv(k); v != "" { return v }; return def }
func defaultIfEmpty(v, def string) string { if strings.TrimSpace(v) == "" { return def }; return v }
func firstNonEmpty(a, b string) string { if strings.TrimSpace(a) != "" { return a }; return b }
func addHeadersFromLooseMap(h http.Header, m map[string]any) {
    for k, v := range m {
        switch vv := v.(type) {
        case string: h.Add(k, vv)
        case []any: for _, it := range vv { if sv, ok := it.(string); ok { h.Add(k, sv) } }
        case []string: for _, sv := range vv { h.Add(k, sv) }
        default: h.Add(k, fmt.Sprint(v))
        }
    }
}
func toStringMap(m map[string]any) map[string]string { out := make(map[string]string, len(m)); for k, v := range m { if sv, ok := v.(string); ok { out[k] = sv } else { out[k] = fmt.Sprint(v) } }; return out }
func substitutePlaceholders(s, flag, token, placeholderFlag string) string { if placeholderFlag == "" { placeholderFlag = "{flag}" }; s = strings.ReplaceAll(s, placeholderFlag, flag); s = strings.ReplaceAll(s, "{token}", token); return s }
func deepSubstitute(v map[string]any, flag, token, placeholderFlag string) map[string]any { out := make(map[string]any, len(v)); for k, val := range v { out[k] = deepSubstituteAny(val, flag, token, placeholderFlag) }; return out }
func deepSubstituteAny(val any, flag, token, placeholderFlag string) any {
    switch t := val.(type) {
    case string: return substitutePlaceholders(t, flag, token, placeholderFlag)
    case map[string]any: return deepSubstitute(t, flag, token, placeholderFlag)
    case []any:
        out := make([]any, len(t))
        for i, it := range t { out[i] = deepSubstituteAny(it, flag, token, placeholderFlag) }
        return out
    default: return val
    }
}


