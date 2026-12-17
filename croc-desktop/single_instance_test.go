package main

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func TestSingleInstanceOptions(t *testing.T) {
	called := 0
	o := singleInstanceOptions(func() { called++ })
	if o == nil || o.UniqueID == "" {
		t.Fatalf("options = %+v, want non-empty UniqueID", o)
	}
	o.OnSecondInstanceLaunch(application.SecondInstanceData{})
	if called != 1 {
		t.Fatalf("focus called %d times, want 1", called)
	}
	// nil focus (window not created yet) must not panic
	singleInstanceOptions(nil).OnSecondInstanceLaunch(application.SecondInstanceData{})
}
