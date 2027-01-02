package resources

import "testing"

func TestNormalizeDiskSizeRequest(t *testing.T) {
	tests := []struct {
		name, gib, legacy, want string
		wantErr                 bool
	}{
		{"both empty", "", "", "", false},
		{"only GiB", "100", "", "100", false},
		{"only legacy", "", "100", "100", false},
		{"both equal", "100", "100", "100", false},
		{"both equal as numbers", "0100", "100", "0100", false},
		{"default in both, any case", "Default", "default", "Default", false},
		{"trimmed", " 60 ", "", "60", false},
		{"differ", "100", "200", "", true},
		{"number and default differ", "100", "default", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := DiskInfo{DiskSizeGiB: tt.gib, DiskSize: tt.legacy, DiskSizeGB: "99"}
			err := NormalizeDiskSizeRequest(&info)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got nil (GiB %q, legacy %q)", info.DiskSizeGiB, info.DiskSize)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if info.DiskSizeGiB != tt.want || info.DiskSize != tt.want {
				t.Errorf("got GiB %q, legacy %q; want both %q", info.DiskSizeGiB, info.DiskSize, tt.want)
			}
			if info.DiskSizeGB != "" {
				t.Errorf("DiskSizeGB = %q, want it cleared in a request", info.DiskSizeGB)
			}
		})
	}
	if err := NormalizeDiskSizeRequest(nil); err != nil {
		t.Errorf("nil info: unexpected error %v", err)
	}
}

func TestResolveDiskSizeGiB(t *testing.T) {
	if got, err := ResolveDiskSizeGiB("", "150", "SizeGiB", "Size"); err != nil || got != "150" {
		t.Errorf("legacy only: got %q, %v; want 150", got, err)
	}
	if got, err := ResolveDiskSizeGiB("150", "", "SizeGiB", "Size"); err != nil || got != "150" {
		t.Errorf("GiB only: got %q, %v; want 150", got, err)
	}
	if _, err := ResolveDiskSizeGiB("150", "200", "SizeGiB", "Size"); err == nil {
		t.Error("differ: expected an error")
	}
}

func TestFillDiskSize(t *testing.T) {
	tests := []struct {
		name, gib, legacy string
		wantGiB, wantGB   string
	}{
		{"GiB set by driver", "50", "", "50", "54"},
		{"legacy only (driver not updated)", "", "100", "100", "107"},
		{"empty", "", "", "", ""},
		{"not a number", "N/A", "", "N/A", "N/A"},
		{"negative copied as is", "-1", "", "-1", "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := DiskInfo{DiskSizeGiB: tt.gib, DiskSize: tt.legacy}
			FillDiskSize(&info)
			if info.DiskSizeGiB != tt.wantGiB || info.DiskSize != tt.wantGiB || info.DiskSizeGB != tt.wantGB {
				t.Errorf("got GiB %q, legacy %q, GB %q; want GiB/legacy %q, GB %q",
					info.DiskSizeGiB, info.DiskSize, info.DiskSizeGB, tt.wantGiB, tt.wantGB)
			}
		})
	}
	FillDiskSize(nil)
}
