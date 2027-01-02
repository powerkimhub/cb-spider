package resources

import "testing"

func TestNormalizeNodeGroupRootDiskSizeRequest(t *testing.T) {
	tests := []struct {
		name, gib, legacy, want string
		wantErr                 bool
	}{
		{"both empty", "", "", "", false},
		{"only GiB", "50", "", "50", false},
		{"only legacy", "", "50", "50", false},
		{"both equal", "50", "50", "50", false},
		{"both equal as numbers", "050", "50", "050", false},
		{"default in both, any case", "Default", "default", "Default", false},
		{"trimmed", " 60 ", "", "60", false},
		{"differ", "50", "60", "", true},
		{"number and default differ", "50", "default", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := NodeGroupInfo{RootDiskSizeGiB: tt.gib, RootDiskSize: tt.legacy, RootDiskSizeGB: "99"}
			err := NormalizeNodeGroupRootDiskSizeRequest(&info)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got nil (GiB %q, legacy %q)", info.RootDiskSizeGiB, info.RootDiskSize)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if info.RootDiskSizeGiB != tt.want || info.RootDiskSize != tt.want {
				t.Errorf("got GiB %q, legacy %q; want both %q", info.RootDiskSizeGiB, info.RootDiskSize, tt.want)
			}
			if info.RootDiskSizeGB != "" {
				t.Errorf("RootDiskSizeGB = %q, want it cleared in a request", info.RootDiskSizeGB)
			}
		})
	}
	if err := NormalizeNodeGroupRootDiskSizeRequest(nil); err != nil {
		t.Errorf("nil info: unexpected error %v", err)
	}
}

func TestFillNodeGroupRootDiskSize(t *testing.T) {
	tests := []struct {
		name, gib, legacy string
		wantGiB, wantGB   string
	}{
		{"GiB set by driver", "40", "", "40", "43"},
		{"legacy only (driver not updated)", "", "35", "35", "38"},
		{"empty", "", "", "", ""},
		{"not retrievable text", "Not Supported", "", "Not Supported", "Not Supported"},
		{"negative copied as is", "-1", "", "-1", "-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info := NodeGroupInfo{RootDiskSizeGiB: tt.gib, RootDiskSize: tt.legacy}
			FillNodeGroupRootDiskSize(&info)
			if info.RootDiskSizeGiB != tt.wantGiB || info.RootDiskSize != tt.wantGiB || info.RootDiskSizeGB != tt.wantGB {
				t.Errorf("got GiB %q, legacy %q, GB %q; want GiB/legacy %q, GB %q",
					info.RootDiskSizeGiB, info.RootDiskSize, info.RootDiskSizeGB, tt.wantGiB, tt.wantGB)
			}
		})
	}
	FillNodeGroupRootDiskSize(nil)

	cluster := ClusterInfo{NodeGroupList: []NodeGroupInfo{{RootDiskSizeGiB: "100"}, {RootDiskSize: "20"}}}
	FillClusterNodeGroupRootDiskSize(&cluster)
	if got := cluster.NodeGroupList[0]; got.RootDiskSize != "100" || got.RootDiskSizeGB != "107" {
		t.Errorf("node group 0: got legacy %q, GB %q; want 100, 107", got.RootDiskSize, got.RootDiskSizeGB)
	}
	if got := cluster.NodeGroupList[1]; got.RootDiskSizeGiB != "20" || got.RootDiskSizeGB != "21" {
		t.Errorf("node group 1: got GiB %q, GB %q; want 20, 21", got.RootDiskSizeGiB, got.RootDiskSizeGB)
	}
	FillClusterNodeGroupRootDiskSize(nil)
}
