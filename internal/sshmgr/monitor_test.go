package sshmgr

import "testing"

func TestParseThermalInfo(t *testing.T) {
	// Absent / invalid readings return nil
	if tc, _ := parseThermalInfo(""); tc != nil {
		t.Fatalf("expected nil for empty thermal input, got %v", *tc)
	}
	if tc, _ := parseThermalInfo("tz:bogus:-273000\nhw:zero:0\nhw:too_high:999000\n"); tc != nil {
		t.Fatalf("expected nil for invalid thermal readings, got %v", *tc)
	}

	// Prefers CPU package sensor over lower-priority zones
	raw := `
tz:acpitz:42000
tz:x86_pkg_temp:51500
hw:nvme:39000
`
	tc, src := parseThermalInfo(raw)
	if tc == nil {
		t.Fatal("expected parsed temperature")
	}
	if *tc != 51.5 || src != "x86_pkg_temp" {
		t.Fatalf("unexpected thermal result: temp=%v src=%q", *tc, src)
	}
}

func TestParseGPUInfo(t *testing.T) {
	if g := parseGPUInfo(""); g != nil {
		t.Fatalf("expected nil for empty GPU output, got %+v", g)
	}

	nv := parseGPUInfo("nv:NVIDIA GeForce RTX 4090, 34, 4200, 24564, 56\n")
	if nv == nil || nv.UtilPct == nil || *nv.UtilPct != 34 || nv.MemUsedMB != 4200 || nv.MemTotalMB != 24564 || nv.TempC == nil || *nv.TempC != 56 {
		t.Fatalf("unexpected nvidia GPU metrics: %+v", nv)
	}

	drm := parseGPUInfo("drm:62:1073741824:8589934592\n")
	if drm == nil || drm.UtilPct == nil || *drm.UtilPct != 62 || drm.MemUsedMB != 1024 || drm.MemTotalMB != 8192 {
		t.Fatalf("unexpected drm GPU metrics: %+v", drm)
	}
}
