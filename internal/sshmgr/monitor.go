package sshmgr

import (
	"bytes"
	"errors"
	"strconv"
	"strings"
	"time"
)

type cpuSample struct {
	total uint64
	idle  uint64
}

type netSample struct {
	rxBytes uint64
	txBytes uint64
}

// GPUMetrics holds optional GPU utilization/memory/thermal stats when a GPU is present.
type GPUMetrics struct {
	Name       string   `json:"name,omitempty"`
	UtilPct    *float64 `json:"utilPercent,omitempty"`
	MemUsedMB  uint64   `json:"memUsedMB,omitempty"`
	MemTotalMB uint64   `json:"memTotalMB,omitempty"`
	TempC      *float64 `json:"tempC,omitempty"`
}

// SystemMetrics holds agentless remote server metrics collected over SSH.
type SystemMetrics struct {
	Hostname   string      `json:"hostname"`
	OS         string      `json:"os"`
	CPUCores   int         `json:"cpuCores"`
	HasCPU     bool        `json:"hasCpu"`
	CPUPercent float64     `json:"cpuPercent"`
	LoadAvg    string      `json:"loadAvg"`
	MemTotalKB uint64      `json:"memTotalKB"`
	MemUsedKB  uint64      `json:"memUsedKB"`
	MemPercent float64     `json:"memPercent"`
	SwapTotal  uint64      `json:"swapTotalKB"`
	SwapUsed   uint64      `json:"swapUsedKB"`
	DiskTotal  string      `json:"diskTotal"`
	DiskUsed   string      `json:"diskUsed"`
	DiskPct    string      `json:"diskPct"`
	NetRxBps   uint64      `json:"netRxBps"`
	NetTxBps   uint64      `json:"netTxBps"`
	HasNet     bool        `json:"hasNet"`
	UptimeSec  uint64      `json:"uptimeSec"`
	TempC      *float64    `json:"tempC,omitempty"`
	TempSource string      `json:"tempSource,omitempty"`
	GPU        *GPUMetrics `json:"gpu,omitempty"`
	LatencyMs  int64       `json:"latencyMs"`
}

const monitorProbeScript = `sh -c '
echo "===HOST==="; hostname 2>/dev/null || true
echo "===CORES==="; nproc 2>/dev/null || grep -c ^processor /proc/cpuinfo 2>/dev/null || echo 1
echo "===STAT==="; head -n 1 /proc/stat 2>/dev/null || true
echo "===LOAD==="; cat /proc/loadavg 2>/dev/null || uptime 2>/dev/null || true
echo "===MEM==="; grep -E "^(MemTotal|MemAvailable|MemFree|Buffers|Cached|SwapTotal|SwapFree):" /proc/meminfo 2>/dev/null || true
echo "===DISK==="; df -h / 2>/dev/null | tail -n 1 || true
echo "===NET==="; cat /proc/net/dev 2>/dev/null || true
echo "===UPTIME==="; cat /proc/uptime 2>/dev/null || true
echo "===THERMAL==="
for z in /sys/class/thermal/thermal_zone*; do
  [ -r "$z/temp" ] && printf "tz:%s:%s\n" "$(cat "$z/type" 2>/dev/null || echo zone)" "$(cat "$z/temp" 2>/dev/null)"
done
for h in /sys/class/hwmon/hwmon*; do
  name=$(cat "$h/name" 2>/dev/null || echo hwmon)
  for t in "$h"/temp*_input; do
    [ -r "$t" ] || continue
    lbl_file="${t%_input}_label"
    lbl=$(cat "$lbl_file" 2>/dev/null || echo "$name")
    printf "hw:%s:%s\n" "$lbl" "$(cat "$t" 2>/dev/null)"
  done
done
echo "===GPU==="
if command -v nvidia-smi >/dev/null 2>&1; then
  nvidia-smi --query-gpu=name,utilization.gpu,memory.used,memory.total,temperature.gpu --format=csv,noheader,nounits 2>/dev/null | head -n 1 | sed "s/^/nv:/"
else
  for g in /sys/class/drm/card*/device; do
    [ -r "$g/gpu_busy_percent" ] || continue
    busy=$(cat "$g/gpu_busy_percent" 2>/dev/null || true)
    vused=$(cat "$g/mem_info_vram_used" 2>/dev/null || echo 0)
    vtot=$(cat "$g/mem_info_vram_total" 2>/dev/null || echo 0)
    printf "drm:%s:%s:%s\n" "$busy" "$vused" "$vtot"
    break
  done
fi
'`

// CollectMetrics runs a lightweight read-only probe over the existing SSH client.
func (s *Session) CollectMetrics() (*SystemMetrics, error) {
	s.mu.Lock()
	closed := s.closed
	s.mu.Unlock()
	if closed || s.dial == nil || s.dial.Client == nil {
		return nil, errors.New("session is closed")
	}

	start := time.Now()
	sess, err := s.dial.Client.NewSession()
	if err != nil {
		return nil, err
	}
	defer sess.Close()

	var stdout bytes.Buffer
	sess.Stdout = &stdout
	timer := time.AfterFunc(6*time.Second, func() {
		_ = sess.Close()
	})
	err = sess.Run(monitorProbeScript)
	timer.Stop()
	if err != nil && stdout.Len() == 0 {
		return nil, err
	}
	latency := time.Since(start).Milliseconds()

	sections := parseSections(stdout.String())
	m := &SystemMetrics{
		Hostname:  strings.TrimSpace(sections["HOST"]),
		LatencyMs: latency,
	}

	if cores, err := strconv.Atoi(strings.TrimSpace(sections["CORES"])); err == nil && cores > 0 {
		m.CPUCores = cores
	} else {
		m.CPUCores = 1
	}

	now := time.Now()
	curCPU := parseProcStat(sections["STAT"])
	curNet := parseProcNet(sections["NET"])

	s.mu.Lock()
	if curCPU != nil && s.prevCPU != nil {
		dt := curCPU.total - s.prevCPU.total
		di := curCPU.idle - s.prevCPU.idle
		if dt > 0 {
			m.CPUPercent = float64(dt-di) * 100.0 / float64(dt)
		}
	}
	if curNet != nil && s.prevNet != nil && !s.prevTime.IsZero() {
		elapsed := now.Sub(s.prevTime).Seconds()
		if elapsed > 0.2 {
			if curNet.rxBytes >= s.prevNet.rxBytes {
				m.NetRxBps = uint64(float64(curNet.rxBytes-s.prevNet.rxBytes) / elapsed)
			}
			if curNet.txBytes >= s.prevNet.txBytes {
				m.NetTxBps = uint64(float64(curNet.txBytes-s.prevNet.txBytes) / elapsed)
			}
		}
	}
	if curCPU != nil {
		m.HasCPU = true
		s.prevCPU = curCPU
	}
	if curNet != nil {
		m.HasNet = true
		s.prevNet = curNet
	}
	s.prevTime = now
	s.mu.Unlock()

	loadFields := strings.Fields(sections["LOAD"])
	if len(loadFields) >= 3 {
		m.LoadAvg = strings.Join(loadFields[:3], " ")
	} else {
		m.LoadAvg = strings.TrimSpace(sections["LOAD"])
	}

	parseMemInfo(sections["MEM"], m)
	parseDiskInfo(sections["DISK"], m)

	upFields := strings.Fields(sections["UPTIME"])
	if len(upFields) >= 1 {
		if f, err := strconv.ParseFloat(upFields[0], 64); err == nil {
			m.UptimeSec = uint64(f)
		}
	}

	if tc, src := parseThermalInfo(sections["THERMAL"]); tc != nil {
		m.TempC = tc
		m.TempSource = src
	}
	m.GPU = parseGPUInfo(sections["GPU"])

	return m, nil
}

func parseSections(raw string) map[string]string {
	out := make(map[string]string)
	var curKey string
	var buf strings.Builder
	for _, line := range strings.Split(raw, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "===") && strings.HasSuffix(trim, "===") && len(trim) > 6 {
			if curKey != "" {
				out[curKey] = strings.TrimSpace(buf.String())
			}
			curKey = strings.TrimSuffix(strings.TrimPrefix(trim, "==="), "===")
			buf.Reset()
			continue
		}
		if curKey != "" {
			buf.WriteString(line)
			buf.WriteByte('\n')
		}
	}
	if curKey != "" {
		out[curKey] = strings.TrimSpace(buf.String())
	}
	return out
}

func parseProcStat(line string) *cpuSample {
	fields := strings.Fields(line)
	if len(fields) < 5 || fields[0] != "cpu" {
		return nil
	}
	var vals []uint64
	var total uint64
	for _, f := range fields[1:] {
		v, err := strconv.ParseUint(f, 10, 64)
		if err != nil {
			continue
		}
		vals = append(vals, v)
		total += v
	}
	if len(vals) < 4 {
		return nil
	}
	idle := vals[3]
	if len(vals) > 4 {
		idle += vals[4] // iowait
	}
	return &cpuSample{total: total, idle: idle}
}

func parseProcNet(raw string) *netSample {
	var rx, tx uint64
	for _, line := range strings.Split(raw, "\n") {
		idx := strings.IndexByte(line, ':')
		if idx < 0 {
			continue
		}
		iface := strings.TrimSpace(line[:idx])
		if iface == "" || iface == "lo" {
			continue
		}
		fields := strings.Fields(line[idx+1:])
		if len(fields) < 10 {
			continue
		}
		r, err1 := strconv.ParseUint(fields[0], 10, 64)
		t, err2 := strconv.ParseUint(fields[8], 10, 64)
		if err1 == nil && err2 == nil {
			rx += r
			tx += t
		}
	}
	return &netSample{rxBytes: rx, txBytes: tx}
}

func parseMemInfo(raw string, m *SystemMetrics) {
	vals := map[string]uint64{}
	for _, line := range strings.Split(raw, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		k := strings.TrimSuffix(fields[0], ":")
		v, err := strconv.ParseUint(fields[1], 10, 64)
		if err == nil {
			vals[k] = v
		}
	}
	m.MemTotalKB = vals["MemTotal"]
	avail, ok := vals["MemAvailable"]
	if !ok {
		avail = vals["MemFree"] + vals["Buffers"] + vals["Cached"]
	}
	if m.MemTotalKB > avail {
		m.MemUsedKB = m.MemTotalKB - avail
	}
	if m.MemTotalKB > 0 {
		m.MemPercent = float64(m.MemUsedKB) * 100.0 / float64(m.MemTotalKB)
	}
	m.SwapTotal = vals["SwapTotal"]
	if m.SwapTotal > vals["SwapFree"] {
		m.SwapUsed = m.SwapTotal - vals["SwapFree"]
	}
}

func parseDiskInfo(raw string, m *SystemMetrics) {
	fields := strings.Fields(raw)
	if len(fields) >= 5 {
		m.DiskTotal = fields[1]
		m.DiskUsed = fields[2]
		m.DiskPct = fields[4]
	}
}

func parseThermalInfo(raw string) (*float64, string) {
	type reading struct {
		tempC    float64
		source   string
		priority int
	}
	var best *reading
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		label := strings.TrimSpace(parts[1])
		valStr := strings.TrimSpace(parts[2])
		rawVal, err := strconv.ParseFloat(valStr, 64)
		if err != nil || rawVal <= 0 {
			continue
		}
		tempC := rawVal
		if tempC > 200 {
			tempC = rawVal / 1000.0
		}
		// Reject sentinel/garbage sensor readings
		if tempC < 5 || tempC > 130 {
			continue
		}
		lower := strings.ToLower(label)
		prio := 1
		if strings.Contains(lower, "package") || strings.Contains(lower, "tctl") ||
			strings.Contains(lower, "x86_pkg_temp") || strings.Contains(lower, "coretemp") ||
			strings.Contains(lower, "cpu") || strings.Contains(lower, "soc") {
			prio = 3
		} else if strings.Contains(lower, "k10temp") || strings.Contains(lower, "acpitz") || strings.Contains(lower, "composite") {
			prio = 2
		}
		if best == nil || prio > best.priority || (prio == best.priority && tempC > best.tempC) {
			best = &reading{tempC: tempC, source: label, priority: prio}
		}
	}
	if best == nil {
		return nil, ""
	}
	val := best.tempC
	return &val, best.source
}

func parseGPUInfo(raw string) *GPUMetrics {
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "nv:") {
			fields := strings.Split(strings.TrimPrefix(line, "nv:"), ",")
			if len(fields) < 4 {
				continue
			}
			g := &GPUMetrics{Name: strings.TrimSpace(fields[0])}
			if u, err := strconv.ParseFloat(strings.TrimSpace(fields[1]), 64); err == nil && u >= 0 && u <= 100 {
				g.UtilPct = &u
			}
			if used, err := strconv.ParseUint(strings.TrimSpace(fields[2]), 10, 64); err == nil {
				g.MemUsedMB = used
			}
			if tot, err := strconv.ParseUint(strings.TrimSpace(fields[3]), 10, 64); err == nil {
				g.MemTotalMB = tot
			}
			if len(fields) >= 5 {
				if tc, err := strconv.ParseFloat(strings.TrimSpace(fields[4]), 64); err == nil && tc > 0 && tc <= 130 {
					g.TempC = &tc
				}
			}
			if g.UtilPct != nil || g.MemTotalMB > 0 || g.Name != "" {
				return g
			}
		} else if strings.HasPrefix(line, "drm:") {
			fields := strings.Split(strings.TrimPrefix(line, "drm:"), ":")
			if len(fields) < 3 {
				continue
			}
			g := &GPUMetrics{Name: "GPU"}
			if u, err := strconv.ParseFloat(strings.TrimSpace(fields[0]), 64); err == nil && u >= 0 && u <= 100 {
				g.UtilPct = &u
			}
			if usedBytes, err := strconv.ParseUint(strings.TrimSpace(fields[1]), 10, 64); err == nil && usedBytes > 0 {
				g.MemUsedMB = usedBytes / (1024 * 1024)
			}
			if totBytes, err := strconv.ParseUint(strings.TrimSpace(fields[2]), 10, 64); err == nil && totBytes > 0 {
				g.MemTotalMB = totBytes / (1024 * 1024)
			}
			if g.UtilPct != nil || g.MemTotalMB > 0 {
				return g
			}
		}
	}
	return nil
}
