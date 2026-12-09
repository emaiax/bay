package parser

import "testing"

func FuzzParse(fuzz *testing.F) {
	fuzz.Add([]byte(`{"name":"app","services":{"web":{"ports":[{"target":3000,"published":"3000"}]}}}`))
	fuzz.Add([]byte(`{"name":"app","services":{"db":{"volumes":[{"type":"volume","source":"pg"}]}},"volumes":{"pg":{"name":"pg_data"}}}`))
	fuzz.Add([]byte(`{"name":"app","services":null,"volumes":null}`))
	fuzz.Add([]byte(`{}`))
	fuzz.Add([]byte(`[]`))
	fuzz.Add([]byte(`{"services":{"a":{"networks":["default"]}}}`))
	fuzz.Fuzz(func(t *testing.T, data []byte) {
		compose, err := Parse(data)
		if err != nil {
			return
		}
		_ = compose.Services()
		_ = compose.Ports()
		_ = compose.Volumes()
	})
}
