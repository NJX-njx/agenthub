package gitrepo

import (
	"reflect"
	"testing"
)

func TestParseTreeEntries(t *testing.T) {
	output := "100644 blob 1111111111111111111111111111111111111111\tREADME.md\n040000 tree 2222222222222222222222222222222222222222\tinternal\n"
	got := parseTreeEntries(output)
	want := []TreeEntry{
		{
			Mode: "100644",
			Type: "blob",
			Hash: "1111111111111111111111111111111111111111",
			Name: "README.md",
		},
		{
			Mode: "040000",
			Type: "tree",
			Hash: "2222222222222222222222222222222222222222",
			Name: "internal",
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseTreeEntries() = %#v, want %#v", got, want)
	}
}

func TestCleanGitPath(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    string
		wantErr bool
	}{
		{name: "normalize slashes", input: "internal\\server\\server.go", want: "internal/server/server.go"},
		{name: "clean dot segments", input: "internal/./server/../server.go", want: "internal/server.go"},
		{name: "reject parent traversal", input: "../secrets.txt", wantErr: true},
		{name: "reject empty path", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := cleanGitPath(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("cleanGitPath(%q) expected error", tt.input)
				}
				return
			}
			if err != nil {
				t.Fatalf("cleanGitPath(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("cleanGitPath(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
