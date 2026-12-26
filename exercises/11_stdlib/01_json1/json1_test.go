package json1

import (
	"reflect"
	"testing"
)

func TestEncode(t *testing.T) {
	tests := []struct {
		in   User
		want string
	}{
		{User{ID: 1, Name: "Ada", Email: "ada@example.com", Password: "secret", Tags: []string{"admin"}},
			`{"id":1,"full_name":"Ada","email":"ada@example.com","tags":["admin"]}`},
		{User{ID: 2, Name: "Bob", Tags: []string{}}, `{"id":2,"full_name":"Bob","tags":[]}`},
	}
	for _, tt := range tests {
		got, err := Encode(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("Encode\n got %s (error %v)\nwant %s", got, err, tt.want)
		}
	}
}

func TestDecode(t *testing.T) {
	u, err := Decode(`{"id":3,"full_name":"Cleo","tags":["a","b"]}`)
	if want := (User{ID: 3, Name: "Cleo", Tags: []string{"a", "b"}}); err != nil || !reflect.DeepEqual(u, want) {
		t.Errorf("Decode = %+v, %v, want %+v", u, err, want)
	}
	for _, bad := range []string{`{"id":3,"emial":"x"}`, `{"id":"three"}`, `{"id":3`} {
		if _, err := Decode(bad); err == nil {
			t.Errorf("Decode(%s) returned no error", bad)
		}
	}
}
