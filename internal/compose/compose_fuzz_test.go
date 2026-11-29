package compose

import "testing"

func FuzzParse(f *testing.F) {
	f.Add([]byte(`{"name":"app","services":{"web":{"ports":[{"target":3000,"published":"3000"}]}}}`))
	f.Add([]byte(`{"name":"app","services":{"db":{"volumes":[{"type":"volume","source":"pg"}]}},"volumes":{"pg":{"name":"pg_data"}}}`))
	f.Add([]byte(`{"name":"app","services":null,"volumes":null}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`[]`))
	f.Add([]byte(`{"services":{"a":{"networks":["default"]}}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		c, err := Parse(data)
		if err != nil {
			return
		}
		_ = c.Services()
		_ = c.Ports()
		_ = c.Volumes()
	})
}
