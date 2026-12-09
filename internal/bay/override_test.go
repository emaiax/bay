package bay

import (
	"reflect"
	"testing"

	"github.com/emaiax/bay/internal/bay/cargo"
	"github.com/emaiax/bay/internal/bay/config"
	"github.com/emaiax/bay/internal/bay/dock"
	"github.com/emaiax/bay/internal/engine/enginetest"
)

func TestSharedVolumes(t *testing.T) {
	main := `{"name": "shop", "services": {"db": {}}, "volumes": {"pgdata": {"name": "shop_pgdata"},
		"cache": {"name": "shop_cache"}}}`
	manifest := config.CargoManifest{
		{Kind: cargo.VolumeCargo, ID: "db", Names: []string{"pgdata"}},
		{Kind: cargo.VolumeCargo, ID: "cache", Names: []string{"cache"}},
	}
	tests := []struct {
		name  string
		modes map[string]string
		want  []SharedVolume
		reads bool
	}{
		{"names each volume in mode share as main does", map[string]string{"db": "share", "cache": "fresh"},
			[]SharedVolume{{"db", dock.Volume{Key: "pgdata", Name: "shop_pgdata"}}}, true},
		{"never reads the Compose of main when no volume is in mode share", map[string]string{"db": "copy"}, nil, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fake := &enginetest.Fake{Configs: map[string]string{"shop": main}}
			hangar := &Hangar{Config: config.Config{Project: "shop", Cargo: manifest}, Engine: fake}
			got, err := hangar.SharedVolumes(t.Context(), test.modes)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Errorf("SharedVolumes = %v, want %v", got, test.want)
			}
			if read := len(fake.Calls) > 0; read != test.reads {
				t.Errorf("calls %v, want a read of main: %v", fake.Calls, test.reads)
			}
		})
	}
}
