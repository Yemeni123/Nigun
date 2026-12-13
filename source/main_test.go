package main

import (
	"context"
	"testing"
)

func TestTags(t *testing.T) {
	bin = "/usr/bin"
	i := Info{Title: "אמן - שיר לדוגמה (Official Video)"}
	if filename(i.tags().Track) != "שיר לדוגמה" {
		t.Fatal(i.tags())
	}
	if e := convert(context.Background(), "fixture", i.tags().Track, "אמן, אמנית", "אלבום", []string{"-ss", "0", "-t", "2"}); e != nil {
		t.Fatal(e)
	}
}
