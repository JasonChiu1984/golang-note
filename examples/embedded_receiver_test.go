package main

import "testing"

type lessonLogger struct{ prefix string }

func (l *lessonLogger) Log(s string) string {
	if l == nil {
		return s
	}
	return l.prefix + s
}

func (l lessonLogger) Name() string { return l.prefix }

type lessonService struct{ *lessonLogger }
type lessonValueService struct{ lessonLogger }

var _ interface{ Log(string) string } = lessonService{}
var _ interface{ Log(string) string } = (*lessonValueService)(nil)

func TestEmbeddedNilPointerMethodPromotion(t *testing.T) {
	var svc lessonService
	if got := svc.Log("started"); got != "started" {
		t.Fatalf("nil-aware pointer receiver: got %q", got)
	}
	svc.lessonLogger = &lessonLogger{prefix: "API: "}
	if got := svc.Log("started"); got != "API: started" {
		t.Fatalf("initialized pointer receiver: got %q", got)
	}
	if got := svc.Name(); got != "API: " {
		t.Fatalf("initialized value receiver: got %q", got)
	}
}

func TestEmbeddedNilPointerValueReceiverNeedsValue(t *testing.T) {
	var svc lessonService
	defer func() {
		if recover() == nil {
			t.Fatal("promoted value receiver needs dereferencing the embedded pointer")
		}
	}()
	_ = svc.Name()
}
