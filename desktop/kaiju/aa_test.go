package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"testing"

	"kaijuengine.com/engine/assets"
	"kaijuengine.com/rendering"
)

func TestCombineStages(t *testing.T) {
	db, err := assets.NewFileDatabase("../../bin/kaiju/game_content")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	original, err := db.Read("combine.frag.spv")
	if err != nil {
		t.Fatal(err)
	}
	check := func(want []byte) {
		t.Helper()
		raw, err := db.ReadText("combine.shader")
		if err != nil {
			t.Fatal(err)
		}
		var data rendering.ShaderData
		if err = json.Unmarshal([]byte(raw), &data); err != nil {
			t.Fatal(err)
		}
		shader := data.Compile()
		for stage, name := range map[string]string{"Vertex": data.VertexSpv, "Fragment": data.FragmentSpv} {
			code, err := db.Read(name)
			if err != nil {
				t.Fatal(err)
			}
			layout := shader.SelectLayout(stage)
			if layout == nil || layout.SHA256 != fmt.Sprintf("%x", sha256.Sum256(code)) {
				t.Fatalf("%s hash mismatched", stage)
			}
			if stage == "Fragment" && !bytes.Equal(code, want) {
				t.Fatal("unexpected fragment")
			}
		}
	}
	check(original)
	if installFragment(db, "combine.shader", []byte("invalid")) == nil {
		t.Fatal("invalid SPIR-V accepted")
	}
	check(original)
	if err := installFragment(db, "combine.shader", original); err != nil {
		t.Fatal(err)
	}
	check(original)
	for _, mode := range []string{"aa", "clouds", "aa-clouds"} {
		t.Run(mode, func(t *testing.T) {
			aa, err := os.ReadFile("../../bin/gofly-" + mode + ".spv")
			if os.IsNotExist(err) {
				t.Skip("run ./desktop/build-aa.sh first")
			}
			if err != nil {
				t.Fatal(err)
			}
			if bytes.Equal(aa, original) {
				t.Fatal("AA variant identical to stock shader")
			}
			if err = installFragment(db, "combine.shader", aa); err != nil {
				t.Fatal(err)
			}
			check(aa)
		})
	}
}

func TestPackedGround(t *testing.T) {
	m := surfaceMaps{color: []byte{1, 2, 3, 255, 4, 5, 6, 255}, orm: []byte{255, 173, 0, 255, 255, 240, 0, 255}}
	if len(m.uploadLayers(false)) != 3 || m.color[3] != 255 {
		t.Fatal("stock maps modified")
	}
	if layers := m.uploadLayers(true); len(layers) != 2 || !bytes.Equal(layers[0], []byte{1, 2, 3, 173, 4, 5, 6, 240}) {
		t.Fatal("roughness packing")
	}
	code, err := os.ReadFile("../../bin/gofly-ground.spv")
	if os.IsNotExist(err) {
		t.Skip("run desktop/build-aa.sh first")
	}
	if err != nil {
		t.Fatal(err)
	}
	db, err := assets.NewFileDatabase("../../bin/kaiju/game_content")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := installFragment(db, "pbr_opaque.shader", code); err != nil {
		t.Fatal(err)
	}
}

func TestLakeStage(t *testing.T) {
	code, err := os.ReadFile("../../bin/gofly-lake.spv")
	if os.IsNotExist(err) {
		t.Skip("run desktop/build-aa.sh first")
	}
	if err != nil {
		t.Fatal(err)
	}
	db, err := assets.NewFileDatabase("../../bin/kaiju/game_content")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := installFragment(db, "ocean.shader", code); err != nil {
		t.Fatal(err)
	}
}
