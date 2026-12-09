package protokit_test

// idstrategy_test.go builds testdata/keys on a record provider other than
// Postgres, under a layout that keys some resources by name
// (schema.IDStrategyResolver), and checks which tables get a surrogate id.

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/golden"
	"github.com/the-protobuf-project/protokit/schema"
)

// keysReader puts testdata/keys in a Tauri store and names Draft's strategy.
type keysReader struct{ oneSchemaReader }

func (keysReader) ReadDatasource(protoreflect.FileDescriptor) schema.Datasource {
	return schema.Datasource{Database: "cache", Schema: "cache", Provider: "tauri-store"}
}

func (keysReader) ReadTable(d protoreflect.MessageDescriptor) schema.TableStructure {
	if d.Name() == "Draft" {
		return schema.TableStructure{ID: schema.IDUUID}
	}
	return schema.TableStructure{}
}

// nameKeyed keys Snapshot, Draft and Payload by name.
type nameKeyed struct{}

func (nameKeyed) ResolveDatasource(string) (string, string, bool, bool) { return "", "", false, false }
func (nameKeyed) DedupeSchemaTable() bool                               { return false }
func (nameKeyed) IDStrategy(fullName string) schema.IDStrategy {
	if strings.HasSuffix(fullName, ".Snapshot") || strings.HasSuffix(fullName, ".Draft") || strings.HasSuffix(fullName, ".Payload") {
		return schema.IDNone
	}
	return schema.IDUnspecified
}

func TestLayoutIDStrategy(t *testing.T) {
	p, err := protogen.Options{}.New(golden.BuildRequest(t, "testdata/keys"))
	if err != nil {
		t.Fatalf("protogen: %v", err)
	}
	ir, err := protokit.Build(p, protokit.Options{}, []schema.FacetReader{keysReader{}}, nameKeyed{})
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	if len(ir.Databases) != 1 || ir.Databases[0].Provider != "tauri_store" {
		t.Fatalf("want one tauri_store database, got %+v", ir.Databases)
	}
	pk := map[string]string{}
	for _, s := range ir.Databases[0].Schemas {
		for _, tb := range s.Tables {
			pk[tb.ProtoMessage] = tb.PKColumn
		}
	}
	for msg, want := range map[string]string{
		"keys.v1.Snapshot": "name", // the layout's IDNone
		"keys.v1.Note":     "id",   // the datasource's default ULID
		"keys.v1.Draft":    "id",   // the reader's UUID wins over the layout
		"keys.v1.Payload":  "id",   // a value object does not consult the layout
	} {
		if pk[msg] != want {
			t.Errorf("%s: primary key %q, want %q", msg, pk[msg], want)
		}
	}
}
