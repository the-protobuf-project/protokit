package protokit_test

// lint_test.go builds testdata/lint with the lint rule as an error. aiphost
// types two packages' resources under the API's DNS name, declared as the
// google.api.default_host, which AIP-123 asks for and lint accepts. splithost
// types one package's resources under two hosts, which splits its tables
// across two schemas, and lint reports.

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/golden"
	"github.com/the-protobuf-project/protokit/schema"
)

func buildLint(t *testing.T, dir string) error {
	t.Helper()
	p, err := protogen.Options{}.New(golden.BuildRequest(t, dir))
	if err != nil {
		t.Fatalf("protogen: %v", err)
	}
	_, err = protokit.Build(p, protokit.Options{Strict: "lint:error"}, []schema.FacetReader{oneSchemaReader{}}, nil)
	return err
}

func TestLintAcceptsDefaultHostAsResourceTypeHost(t *testing.T) {
	if err := buildLint(t, "testdata/lint/aiphost"); err != nil {
		t.Fatalf("an AIP-123 service name is not a lint problem: %v", err)
	}
}

func TestLintReportsAPackageSplitAcrossHosts(t *testing.T) {
	err := buildLint(t, "testdata/lint/splithost")
	if err == nil {
		t.Fatal("one package typed under two hosts built without a lint problem")
	}
	for _, want := range []string{
		`package "calendar.v1": resource types use several hosts ["calendar.v1" "calendar"]`,
		`message "Calendar": resource type host "calendar" is neither package "calendar.v1"`,
	} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("missing %q in:\n%v", want, err)
		}
	}
	if strings.Contains(err.Error(), `message "Event"`) {
		t.Errorf("the package-named host was reported:\n%v", err)
	}
}
