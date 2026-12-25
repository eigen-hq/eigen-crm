package cell

import (
	"testing"

	"github.com/eigen-hq/eigen-kit/fault"
)

// What now is part of every refusal, a sentence at an app like this one and steps at the platform.
func TestARefusalSaysWhatNow(t *testing.T) {
	for _, c := range []struct{ raw, now string }{
		{`{"error":"No room","code":"full","detail":"The disk is full.","next":[{"text":"Make room.","operation":"grow"},{"text":"Or ask here:","link":"https://help.example"}],"raw":"x"}`, "Make room. Or ask here: https://help.example"},
		{`{"error":"No room","code":"full","detail":"The disk is full.","next":"Make room."}`, "Make room."},
		{`{"error":"No room","code":"full","detail":"The disk is full."}`, ""},
	} {
		f := refused([]byte(c.raw), 409)
		if f == nil {
			t.Fatalf("%s: not read", c.raw)
		}
		if s := f.Say("en"); s != (fault.Said{Error: "No room", Code: "full", Detail: "The disk is full.", Next: c.now}) || f.Status != 409 {
			t.Errorf("%s: %+v", c.raw, s)
		}
	}
	for _, raw := range []string{"", "Bad Gateway", `{"message":"no"}`} {
		if f := refused([]byte(raw), 502); f != nil {
			t.Errorf("%q: %+v", raw, f)
		}
	}
}
