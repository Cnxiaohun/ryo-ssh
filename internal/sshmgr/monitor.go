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

// SystemMetrics holds agentless remote server metrics collected over SSH.
type SystemMetrics struct {
	Hostname   string  `json:"hostname"`
	OS         string  `json:"os"`
	CPUCores   int     `json:"cpuCores"`
	CPUPercent float64 `json:"cpuPercent"`
	LoadAvg    string  `json:"loadAvg"`
	MemTotalKB uint64  `json:"memTotalKB"`
	MemUsedKB  uint64  `json:"memUsedKB"`
	MemPercent float64 `json:"memPercent"`
	SwapTotal  uint64  `json:"swapTotalKB"`
	SwapUsed   uint64  `json:"swapUsedKB"`
	DiskTotal  string  `json:"diskTotal"`
	DiskUsed   string  `json:"diskUsed"`
	DiskPct    string  `json:"diskPct"`
	NetRxBps   uint64  `json:"netRxBps"`
	NetTxBps   uint64  `json:"netTxBps"`
	UptimeSec  uint64  `json:"uptimeSec"`
	LatencyMs  int64   `json:"latencyMs"`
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
		s.prevCPU = curCPU
	}
	if curNet != nil {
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
