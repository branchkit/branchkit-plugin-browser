package main

import (
	"errors"
	"testing"

	"github.com/branchkit/plugin-sdk-go"
)

// A removal that removed nothing is ok only when nothing is left: an edit the
// platform kept is reported, not passed off as removed.
func TestAckUnlessKept(t *testing.T) {
	stored := []branchkit.CommandOverride{{Action: "browser.scroll", DefaultPattern: "scroll down", NewPattern: "zoom"}}
	for _, c := range []struct {
		name                 string
		all                  []branchkit.CommandOverride
		err                  error
		action, base, phrase string
		ok                   bool
	}{
		{"nothing stored", nil, nil, "browser.scroll", "scroll down", "", true},
		{"override kept", stored, nil, "browser.scroll", "scroll down", "", false},
		{"alias kept", stored, nil, "browser.scroll", "scroll down", "zoom", false},
		{"another alias", stored, nil, "browser.scroll", "scroll down", "drop", true},
		{"another command", stored, nil, "browser.back", "scroll down", "", true},
		{"list failed", nil, errors.New("down"), "browser.scroll", "scroll down", "", false},
	} {
		if _, err := ackUnlessKept(c.all, c.err, c.action, c.base, c.phrase); (err == nil) != c.ok {
			t.Errorf("%s: err = %v, want ok = %v", c.name, err, c.ok)
		}
	}
}
