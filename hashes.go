package brutalinks

import (
	"bytes"
	"strconv"
	"strings"

	vocab "github.com/go-ap/activitypub"
	"github.com/google/uuid"
)

// Hash is a local type for string, it should hold a [32]byte array actually
type Hash []byte

// AnonymousHash is the sha hash for the anonymous account
var (
	AnonymousHash = Hash{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	SystemHash    = Hash{0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
)

func HashFromIRI(i vocab.IRI) Hash {
	//_, h := path.Split()
	pieces := strings.Split(strings.TrimRight(i.String(), "/"), "/")
	for i := len(pieces) - 1; i >= 0; i-- {
		piece := pieces[i]
		if h := HashFromString(piece); !bytes.Equal(h, AnonymousHash) {
			return h
		}
	}
	return AnonymousHash
}

func HashFromItem(obj vocab.Item) Hash {
	if obj == nil {
		return AnonymousHash
	}
	iri := obj.GetLink()
	if len(iri) == 0 {
		return AnonymousHash
	}
	return HashFromIRI(iri)
}

func HashFromString(s string) Hash {
	if len(s) == 0 {
		return AnonymousHash
	}
	if _, err := strconv.ParseInt(s, 10, 64); err == nil {
		hh := [16]byte{}
		bs := []byte(s)
		st := len(bs) - 1
		eh := len(hh) - 1
		for i := st; i >= 0; i-- {
			hh[eh] = bs[i]
			eh--
			if eh == 0 {
				break
			}
		}
		return hh[:]
	}
	if u, err := uuid.Parse(s); err == nil {
		hh, _ := u.MarshalBinary()
		return hh
	}
	return []byte(s)
}

// String returns the hash as a string
func (h Hash) String() string {
	if uu, err := uuid.ParseBytes(h); err == nil {
		return uu.String()
	}
	return string(h)
}

// MarshalText
func (h Hash) MarshalText() ([]byte, error) {
	return []byte(h.String()), nil
}

func (h Hash) IsValid() bool {
	ll := len(h)
	return ll > 0 && h[ll-1] != 0
}

type Hashes []Hash

func (h Hashes) Contains(s Hash) bool {
	for _, hh := range h {
		if bytes.Equal(hh, s) {
			return true
		}
	}
	return false
}

func (h Hashes) String() string {
	str := make([]string, len(h))
	for i, hh := range h {
		str[i] = hh.String()
	}
	return strings.Join(str, ", ")
}
