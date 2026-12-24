package proto

import (
	"bytes"
	"strings"
	"testing"
)

// FuzzDecode feeds the message parser arbitrary bodies. It must never panic,
// and what it accepts must encode again to a body it reads the same way.
func FuzzDecode(f *testing.F) {
	seeds := validMessages()
	for i := range seeds {
		f.Add(mustEncode(f, seeds[i]))
	}
	f.Add([]byte(`{"type":"hello","version":2,"future":true}`))
	f.Add([]byte(`{"type":"open","files":[{"path":"a","content":"!"}]}`))
	f.Add([]byte("{\"type\":\"error\",\"code\":\"\xff\"}"))
	f.Fuzz(func(t *testing.T, body []byte) {
		m, err := decode(body)
		if err != nil {
			if strings.ContainsFunc(err.Error(), unprintable) {
				t.Fatalf("the error for %q has characters that do not print: %q", body, err)
			}
			return
		}
		again, err := encode(m)
		if err != nil {
			t.Fatalf("decode accepted %q, but encode refuses it: %v", body, err)
		}
		m2, err := decode(again)
		if err != nil {
			t.Fatalf("encode wrote %q, which decode refuses: %v", again, err)
		}
		if third := mustEncode(t, m2); !bytes.Equal(third, again) {
			t.Fatalf("the message changed in a round trip: %q, then %q", again, third)
		}
	})
}

// FuzzHelperHandshake feeds the helper's handshake arbitrary input, as a
// stranger on the helper's port could. It must never panic or succeed.
func FuzzHelperHandshake(f *testing.F) {
	// A hello and then a proof under another key reach the helper's proof check.
	f.Add(frames(f, zeroHello, Message{
		Type:  TypeProof,
		Proof: proof(otherKey, reditLabel, zeroChallenge, zeroChallenge),
	}))
	f.Add([]byte{0, 0, 0, 2, '{', '}'})
	f.Add([]byte{255, 255, 255, 255})
	f.Fuzz(func(t *testing.T, input []byte) {
		s := &script{in: bytes.NewReader(input)}
		if c, err := HandshakeHelper(s, oneKey(testKey), zeros{}); err == nil || c != nil {
			t.Fatalf("the handshake succeeded without the key, on input %q", input)
		}
	})
}
