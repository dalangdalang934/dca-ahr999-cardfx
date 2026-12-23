package dcasolver

import (
	"math"
	"testing"
	"github.com/dalangdalang934/dca-ahr999-cardfx/cardfx"
)

func TestRequiredAddAndAhr999(t *testing.T) {
	quote, qty, err := RequiredAddQuote(1.0, 100.0, 50.0, 75.0)
	if err != nil || math.Abs(qty-1.0) > 1e-9 || math.Abs(quote-50.0) > 1e-9 {
		t.Fatalf("unexpected solver output: quote=%v qty=%v err=%v", quote, qty, err)
	}
	_, idx, _, zone, err := EvaluateAhr999(60000, 58000, 1230940800, 1735000000)
	if err != nil || idx <= 0 || zone == "" {
		t.Fatalf("ahr999 failed: idx=%v zone=%s err=%v", idx, zone, err)
	}
	s, err := cardfx.EffectiveRate(7.20, 1.0, 1.2, 0.0)
	if err != nil || s.TotalDragPct <= 2.0 {
		t.Fatalf("cardfx failed: %+v %v", s, err)
	}
}
