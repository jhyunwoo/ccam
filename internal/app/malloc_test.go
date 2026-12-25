package app

import (
	"reflect"
	"testing"
)

func TestDropMallocLogging(t *testing.T) {
	in := []string{"HOME=/h", "MallocStackLogging=0", "MallocStackLoggingNoCompact=1", "MallocSpaceEfficient=1", "X=MallocStackLogging=1"}
	want := []string{"HOME=/h", "MallocSpaceEfficient=1", "X=MallocStackLogging=1"}
	if got := dropMallocLogging(in); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
