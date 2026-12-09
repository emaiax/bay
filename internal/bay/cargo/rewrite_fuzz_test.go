package cargo

import "testing"

func FuzzRender(fuzz *testing.F) {
	fuzz.Add("PORT=3000\nURL=http://localhost:3000\n")
	fuzz.Add("FOO=bar")
	fuzz.Add("\x00")
	fuzz.Add("export API=http://127.0.0.1:8080/v1\n# comment\n\n")
	fuzz.Add("A=1\n# bay:begin\nBAY_DOCK=1\n# bay:end\n")
	fuzz.Add("not a dotenv line\n")
	fuzz.Add("")
	ports := []Port{{From: "3000", To: "13000"}, {From: "8080", To: "18080"}}
	vars := []Var{{Name: "PORT", Value: "13000"}}
	block := []Var{{Name: "BAY_DOCK", Value: "1"}}
	fuzz.Fuzz(func(t *testing.T, source string) {
		out, _, err := Render(source, ".env", ports, vars, block)
		if err != nil {
			return
		}
		// Rendering an already-rendered dotenv must always succeed without error.
		if _, _, err := Render(out, ".env", nil, vars, block); err != nil {
			t.Fatalf("second Render failed: %v", err)
		}
	})
}
