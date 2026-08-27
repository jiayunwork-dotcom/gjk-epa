package trail

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"gjk-epa/internal/gjk"
)

type Record struct {
	Name     string  `json:"name"`
	Contact  string  `json:"contact"`
	Distance float64 `json:"distance"`
	Depth    float64 `json:"depth"`
	NormalX  float64 `json:"normal_x"`
	NormalY  float64 `json:"normal_y"`
}

func FromResult(name string, r gjk.Result) Record {
	return Record{
		Name:     name,
		Contact:  r.Outcome.String(),
		Distance: r.Distance,
		Depth:    r.Depth,
		NormalX:  r.Normal.X,
		NormalY:  r.Normal.Y,
	}
}

func WriteFile(path string, rec Record) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func ReadFile(path string) (Record, error) {
	var rec Record
	b, err := os.ReadFile(path)
	if err != nil {
		return rec, err
	}
	if len(b) == 0 {
		return rec, fmt.Errorf("trail: empty file %s", path)
	}
	if err := json.Unmarshal(b, &rec); err != nil {
		return rec, err
	}
	if rec.Contact == "" {
		return rec, fmt.Errorf("trail: missing contact")
	}
	return rec, nil
}

func (rec Record) Matches(other Record, tol float64) bool {
	if rec.Contact != other.Contact {
		return false
	}
	if abs(rec.Distance-other.Distance) > tol {
		return false
	}
	if abs(rec.Depth-other.Depth) > tol {
		return false
	}
	return true
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}
