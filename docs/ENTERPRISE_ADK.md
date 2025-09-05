# Enterprise/Hybrid Attack–Defense Killer (Design Guide)

Mục tiêu: mở rộng hệ thống theo kịch bản Enterprise/Hybrid (đa IP, đa service, đa protocol), script‑agnostic (nhận output thô từ bất kỳ exploit), tự detect flag, auto‑submit, hỗ trợ OOB, điều phối bằng Redis Streams, có stop‑key/cap/CB/knowledge.

---

## 0) Phạm vi & Định nghĩa xong

- Đội có 01 máy chủ vật lý; trong mạng có nhiều tài sản: AD, Exchange, ESXi/vCenter, SIEM (Splunk/ELK/Wazuh), pfSense/WAF…
- Hệ thống phải:
  - Nhận output từ mọi exploit/script (không cần biết nội dung), detect flag, auto‑submit an toàn (idempotent).
  - Điều phối job đa giao thức (tùy chọn) với rate limit, attempt cap, circuit breaker, stop‑key.
  - Hỗ trợ OOB (Interactsh) đầy đủ: rotate/renew/dedupe.
  - Báo cáo/health/giám sát tối thiểu phục vụ vận hành trong trận.

---

## 1) Kiến trúc tổng thể

```
[External Scripts/Tools] --(raw output)--> adk.detect.in
                                      └─> [worker-detect-flag] --flag--> adk.flag.events
                                                              └─> [submitter] --HTTP--> Scoreboard

[Executors (optional): http/ad/ews/vsphere] <--- adk.tasks.in (orchestrated)
   └─> tasks.result (signal/flag) -> adk.flag.events

[worker-oob] <-> Interactsh  ──(flag)──> adk.flag.events

[Collectors: splunk/elk/wazuh] --(ioc/alert/raw)--> adk.detect.in or adk.tasks.in

[dlq-replayer]  adk.replay.dlq(.cold) -> adk.replay.queue
[reporter] -> adk.report.queue -> [report-sender] -> Telegram/Email
```

Thành phần lõi:
- Redis Streams (bus), SQLite/Postgres (knowledge), các workers (detect‑flag, submitter, oob, executors, collectors, defense bot), reporter/sender, dlq‑replayer.

---

## 2) Streams & Groups (tối thiểu)

- `adk.detect.in` (group: detect): Nhận raw output từ script/collector/OOB hợp nhất.
- `adk.flag.events` (group: submit): Sự kiện flag đã chuẩn hóa để submit.
- `adk.report.queue` (group: report): Báo cáo chunked gửi Telegram/Email.
- (tùy chọn) `adk.tasks.in` / `adk.tasks.result` (group: orchestrate): Điều phối job đa giao thức khi muốn chạy từ trong hệ.
- DLQ: `adk.replay.dlq`, `adk.replay.dlq.cold` (cho HTTP/đường replay nếu dùng executors web).

Groups gợi ý: `detect`, `submit`, `report`, `replay`.

---

## 3) Message Schemas (v1)

### 3.1 DetectIn (đầu vào thô)

Required:
- `round_id` (string)
- `team_id` (string)
- `source` (string, tên script/công cụ, ví dụ: `kerberoast_v1`, `ews_find_attach`)
- `content` (string, raw output; hệ thống sẽ tự decode best‑effort)

Optional:
- `protocol` (http/ldap/winrm/smb/ews/vsphere/…)
- `host` / `ip` (string)
- `service_key` | `service_name` (string; HTTP: `/users`…)
- `path` (HTTP path nếu có)
- `task_id` | `seed_id` (string)
- `test_mode` ("0" | "1")
- `tags` (string, CSV)

Ingress options:
- Redis: `XADD adk.detect.in * round_id 3 team_id teamA source myexp content "<RAW>"`
- HTTP: `POST /api/detect` (JSON body cùng trường)
- CLI: `adkctl detect --round 3 --team teamA --source myexp --file out.txt`

### 3.2 FlagEvent (chuẩn để submit)

Required:
- `round_id`, `team_id`, `flag_value`, `flag_hash`, `source`

Optional:
- `protocol`, `host`, `service_key`|`service_name`, `path`
- `seed_id`|`task_id`, `meta` (sig/len/status), `test_mode`

Producer: `worker-detect-flag`, `worker-oob`, executors (khi tự detect).

---

## 4) Workers & Hành vi

### 4.1 worker-detect-flag (script‑agnostic)
- Consume: `adk.detect.in`.
- Decode pipeline: URL‑decode → Base64 → Hex (best‑effort, không phá định dạng khi không chắc).
- Regex: nhiều mẫu (`policy.flag.patterns`), chọn match sớm/đầu tiên, cắt an toàn.
- Dedupe: `adk:flag:dedupe:<round>:<hash8>` (TTL = round), không log flag thô (mask khi debug).
- Emit: `adk.flag.events` (đính kèm meta protocol/host/service/path nếu có).

### 4.2 submitter (auto‑submit)
- Consume: `adk.flag.events`.
- Dedupe theo round+hash, submit scoreboard (YAML/ENV):
  - `ADK_SUBMIT_URL` hoặc `ADK_SUBMIT_BASE` + `ADK_SUBMIT_PATH`.
  - `ADK_SUBMIT_MODE` (get|post-form|post-json|post-raw), `flag_param` (hoặc `-`), `token_header`/`token_param`, `content_type`, `body_template`.
  - Retry: `ADK_SUBMIT_RETRIES`, `ADK_SUBMIT_RETRY_DELAY_MS`; pacing RPS.
- On success:
  - Ghi DB (attempts/success/knowledge) nếu bật.
  - Đặt stop‑keys:
    - Service‑level: `adk:stop:<round>:<team>:<service>` (hoặc theo `{team,host,service_name}` nếu Enterprise keying được bật).
    - Absolute (HTTP): `adk:stopabs:<round>:<team>:METHOD|path|sorted_query`.
- Test‑mode: vẫn submit endpoint test; có thể bỏ stop/cap theo policy.

### 4.3 worker-oob
- Interactsh client: register/poll, auto‑rotate/renew/counters.
- Dedupe/signal: emit trực tiếp `adk.flag.events` (hoặc bơm `adk.detect.in` nếu muốn 1 đường).

### 4.4 dlq-replayer / reporter / report-sender
- `dlq-replayer`: cứu transient (0/5xx), tôn trọng CB/round; chuyển round cũ sang `.cold`.
- `reporter`: tổng hợp coverage/FAIL/SUCCESS theo round, chunk vào `adk.report.queue`.
- `report-sender`: Telegram/email, pacing, retry, dedupe `adk:report:sent:*`.

### 4.5 (Tùy chọn) Executors nội bộ
- `executor-http`: HTTP gửi chuẩn + ladder mutators (khi muốn spray/quy hoạch).
- `executor-ad`/`executor-ews`/`executor-vsphere`: khi cần orchestrate từ bus.

---

## 5) Stop‑keys, CB, Budget (Enterprise)

- Stop‑keys:
  - Service‑level: `{round, team, host, service_name}` (Enterprise) hoặc `{round, team, service_key}` (HTTP bucket).
  - Absolute (HTTP): `{METHOD|path|sorted_query}`.
- Circuit Breaker:
  - Per `{team,host,service_name}` (hoặc `{team,service_key}` với HTTP), ERROR window/backoff exponential.
- Budget/Quota:
  - RPS/attempt‑cap per combo; cooldown khi `BLOCKED_WAF`/blocked driver.
  - Priority: IOC/alerts > last_success > untried.

---

## 6) SIEM Collectors & Defense

- Collectors (Splunk/ELK/Wazuh): REST query (IOC/alerts), normalize →
  - Đẩy `adk.detect.in` (khi alert kèm snippet/flag);
  - Hoặc bơm seed/task vào `adk.tasks.in`/HTTP spray;
  - Có thể phát `defense.cmds` (block pfSense) khi IOC nghiêm trọng.
- Defense bot (pfSense):
  - Consume `defense.cmds` và tín hiệu CB/IOC → cập nhật alias/rule TTL; audit/log.

---

## 7) API/CLI tích hợp Script Ngoài

- Redis (khuyến nghị, nhanh):
  - `XADD adk.detect.in * round_id 3 team_id teamA source myexp content "<RAW_OUTPUT>"`
- HTTP:
  - `POST /api/detect` (JSON DetectIn v1), token header, rate limit.
- CLI:
  - `adkctl detect --round 3 --team teamA --source myexp --file out.txt`

Lưu ý:
- Nếu không có meta (host/service/path), hệ thống vẫn submit; stop‑key chi tiết có thể không đặt đầy đủ.
- Nếu có meta, auto‑submit sẽ đặt stop chính xác (service‑level/absolute HTTP) → tiết kiệm quota.

---

## 8) Policy & Config

- `policy.flag.patterns`: regex các dạng flag của giải.
- Submitter YAML/ENV: URL/method/mode/token/header/query/form/json/body_template.
- Budget/CB: `per_team_rps`, `attempt_cap`, `CB_*`, `stop_key_ttl_minutes`, cooldown WAF/blocked.
- OOB: `ADK_OOB_ENABLE`, `ADK_OOB_SERVERS`, backoff/rotate/renew.

---

## 9) Monitoring & Health

- `/health` JSON: status, redis_ok, `streams[*].length`, `groups[*].pending`, `pending_total`, `dlq_size`.
- `/metrics` (khuyến nghị): attempts/success/fail, cb_open, queue_depth, rps.
- Telegram report: strict mode nếu cần chỉ gửi khi allSucceeded|allExhausted.

---

## 10) Triển khai (Compose)

- Services khuyến nghị: `redis`, `adk` (gộp workers nhẹ), `dlq-replayer`, `reporter`, `report-sender`, `worker-oob`.
- Mạng nội bộ Docker; token cho HTTP gateway; volume SSD cho SQLite/logs; log rotation.

---

## 11) Milestone MVP (1–2 ngày)

1) Streams & wrappers; `worker-detect-flag`, `submitter`, `worker-oob`.
2) Dedupe per round; stop‑keys; policy flag regex; submit config.
3) Reporter/sender; `/health`; dlq‑replayer.
4) (tuỳ thời gian) collectors SIEM cơ bản.

---

## 12) Security & Safety

- Kill‑switch; test‑mode; mask secrets/flags trong log; sandbox subprocess nếu dùng executors nội bộ.
- ACL Redis/HTTP; token cho API; không lưu flag thô dài hạn.

---

## 13) Phụ lục: Ví dụ FlagEvent

```
{
  "round_id": "3",
  "team_id": "teamA",
  "flag_value": "FLAG{abc...}",
  "flag_hash": "1a2b3c4d",
  "source": "myexp",
  "protocol": "http",
  "host": "10.0.1.20",
  "service_key": "/users",
  "path": "/users?id=1",
  "meta": {"status": 200, "sig": "200:1234:deadbeef"}
}
```

Hệ thống sẽ dedupe (round+hash), submit, và đặt stop‑key tương ứng.


