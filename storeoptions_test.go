package protokit_test

// storeoptions_test.go builds testdata/storeoptions under a reader supplying
// the structure added in v1.4.6 -- ColumnStructure.Nullable, .Parent and
// .NoConstraint, TableStructure.SkipPagingIndex, EnumStructureReader and
// OneofStructureReader -- and checks what each does to the IR. The reader keys
// its answers on node names, so the protos carry no options of their own.

import (
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/compiler/protogen"
	"google.golang.org/protobuf/reflect/protoreflect"

	"github.com/the-protobuf-project/protokit"
	"github.com/the-protobuf-project/protokit/golden"
	"github.com/the-protobuf-project/protokit/schema"
)

type storeOptionsReader struct{}

var (
	_ schema.EnumStructureReader  = storeOptionsReader{}
	_ schema.OneofStructureReader = storeOptionsReader{}
)

func (storeOptionsReader) Key() string                                             { return "storeoptions" }
func (storeOptionsReader) ReadFile(protoreflect.FileDescriptor) (any, error)       { return nil, nil }
func (storeOptionsReader) ReadMessage(protoreflect.MessageDescriptor) (any, error) { return nil, nil }
func (storeOptionsReader) ReadField(protoreflect.FieldDescriptor) (any, error)     { return nil, nil }

func (storeOptionsReader) ReadDatasource(protoreflect.FileDescriptor) schema.Datasource {
	return schema.Datasource{Database: "lib", Schema: "lib", Provider: "postgres"}
}

func (storeOptionsReader) ReadTable(d protoreflect.MessageDescriptor) schema.TableStructure {
	switch d.Name() {
	case "Note":
		return schema.TableStructure{SkipPagingIndex: true}
	case "Book":
		// A declared index naming the field isbn_code, whose column is isbn.
		return schema.TableStructure{Indexes: []*schema.Index{{Name: "uq_isbn", Columns: []string{"isbn_code"}, Unique: true}}}
	}
	return schema.TableStructure{}
}

func (storeOptionsReader) ReadColumn(d protoreflect.FieldDescriptor) schema.ColumnStructure {
	switch d.Name() {
	case "rack":
		return schema.ColumnStructure{Column: "rack_id", Parent: "shelf"}
	case "status":
		return schema.ColumnStructure{Nullable: schema.NullNotNull}
	case "subtitle":
		return schema.ColumnStructure{Nullable: schema.NullNullable}
	case "author":
		return schema.ColumnStructure{NoConstraint: true}
	case "isbn_code":
		return schema.ColumnStructure{Column: "isbn"}
	case "authors":
		return schema.ColumnStructure{NoConstraint: true}
	}
	switch d.FullName() {
	case "storeoptions.v1.Rack.create_time":
		return schema.ColumnStructure{Nullable: schema.NullNullable}
	case "storeoptions.v1.Rack.delete_time":
		return schema.ColumnStructure{Nullable: schema.NullNotNull}
	}
	return schema.ColumnStructure{}
}

func (storeOptionsReader) ReadEnum(d protoreflect.EnumDescriptor) schema.EnumStructure {
	return schema.EnumStructure{Text: d.Name() == "Status"}
}

func (storeOptionsReader) ReadEnumValue(d protoreflect.EnumValueDescriptor) schema.EnumValueStructure {
	if d.Name() == "STATUS_DRAFT" {
		return schema.EnumValueStructure{Stored: "draft"}
	}
	return schema.EnumValueStructure{}
}

func (storeOptionsReader) ReadOneof(d protoreflect.OneofDescriptor) schema.OneofStructure {
	return schema.OneofStructure{NoDiscriminator: d.Name() == "availability"}
}

func buildStoreOptions(t *testing.T) map[string]*schema.Table {
	t.Helper()
	p, err := protogen.Options{}.New(golden.BuildRequest(t, "testdata/storeoptions"))
	if err != nil {
		t.Fatalf("protogen: %v", err)
	}
	ir, err := protokit.Build(p, protokit.Options{}, []schema.FacetReader{storeOptionsReader{}}, nil)
	if err != nil {
		t.Fatalf("build: %v", err)
	}
	tables := map[string]*schema.Table{}
	for _, s := range ir.Databases[0].Schemas {
		for _, tb := range s.Tables {
			tables[tb.ModelName] = tb
		}
	}
	return tables
}

func col(t *testing.T, tb *schema.Table, name string) *schema.Column {
	t.Helper()
	for _, c := range tb.Columns {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func indexes(tb *schema.Table) []string {
	var out []string
	for _, idx := range tb.Indexes {
		out = append(out, idx.Name+"("+strings.Join(idx.Columns, ",")+")")
	}
	return out
}

func TestStoreOptions(t *testing.T) {
	tables := buildStoreOptions(t)
	book, note, shelf := tables["Book"], tables["Note"], tables["Shelf"]

	t.Run("a named parent column is the parent: none is added, paging uses it", func(t *testing.T) {
		if c := col(t, book, "shelf_id"); c != nil {
			t.Errorf("shelf_id was synthesized beside rack_id")
		}
		if !slices.Equal(book.ParentColumns, []string{"rack_id"}) {
			t.Errorf("ParentColumns = %v, want [rack_id]", book.ParentColumns)
		}
		if !slices.Contains(indexes(book), "idx_books_rack_id_id(rack_id,id)") {
			t.Errorf("indexes = %v, want the paging index on (rack_id, id)", indexes(book))
		}
	})

	t.Run("skip_paging_index leaves the parent an ordinary FK index", func(t *testing.T) {
		want := []string{"idx_notes_shelf_id(shelf_id)"}
		if got := indexes(note); !slices.Equal(got, want) {
			t.Errorf("indexes = %v, want %v", got, want)
		}
	})

	t.Run("nullable decides NULL apart from field_behavior", func(t *testing.T) {
		if c := col(t, book, "status"); !c.NotNull || c.Optional {
			t.Errorf("status: NotNull=%v Optional=%v, want NOT NULL", c.NotNull, c.Optional)
		}
		if c := col(t, book, "subtitle"); c.NotNull || !c.Optional {
			t.Errorf("subtitle: NotNull=%v Optional=%v, want nullable", c.NotNull, c.Optional)
		}
	})

	t.Run("a reference with no constraint is a plain column, recorded and resolved", func(t *testing.T) {
		if c := col(t, book, "author"); c.FKModel != "" {
			t.Errorf("author has FKModel %q", c.FKModel)
		}
		for _, fk := range book.ForeignKeys {
			if fk.Column == "author" {
				t.Errorf("author has a foreign key")
			}
		}
		for _, idx := range book.Indexes {
			if slices.Equal(idx.Columns, []string{"author"}) {
				t.Errorf("author has an index of its own")
			}
		}
		if len(book.SoftReferences) != 1 || book.SoftReferences[0].ReferencedTable != "authors" || book.SoftReferences[0].ReferencedColumn != "id" {
			t.Errorf("SoftReferences = %+v, want one to authors(id)", book.SoftReferences)
		}
	})

	t.Run("a text enum keeps the stored strings and defaults to one", func(t *testing.T) {
		c := col(t, book, "status")
		if c.Enum == nil || !c.Enum.Text {
			t.Fatalf("status enum = %+v, want Text", c.Enum)
		}
		var got []string
		for _, v := range c.Enum.Values {
			got = append(got, v.MapName)
		}
		if !slices.Equal(got, []string{"draft", "ARCHIVED"}) {
			t.Errorf("stored values = %v", got)
		}
		if c.Enum.Values[1].Number != 2 {
			t.Errorf("ARCHIVED number = %d, want 2", c.Enum.Values[1].Number)
		}
		if c.Default != "draft" {
			t.Errorf("default = %q, want the first stored string", c.Default)
		}
	})

	t.Run("a oneof without a discriminator keeps its members only", func(t *testing.T) {
		if col(t, book, "availability_case") != nil {
			t.Errorf("availability_case was added")
		}
		if col(t, book, "publish_time") == nil || col(t, book, "embargo") == nil {
			t.Errorf("a member column is missing")
		}
	})

	t.Run("a declared index may name the field", func(t *testing.T) {
		if !slices.Contains(indexes(book), "uq_isbn(isbn)") {
			t.Errorf("indexes = %v, want uq_isbn on the isbn column", indexes(book))
		}
		for _, idx := range book.Indexes {
			if idx.Name == "uq_isbn" && idx.AutoNamed {
				t.Errorf("a declared name is marked AutoNamed")
			}
			if idx.Name == "idx_books_rack_id_id" && !idx.AutoNamed {
				t.Errorf("a generated name is not marked AutoNamed")
			}
		}
	})

	t.Run("explicit nullability wins over the AIP system-field convention", func(t *testing.T) {
		rack := tables["Rack"]
		if c := col(t, rack, "create_time"); c.NotNull {
			t.Errorf("create_time is NOT NULL despite NullNullable")
		}
		if c := col(t, rack, "delete_time"); !c.NotNull {
			t.Errorf("delete_time is nullable despite NullNotNull")
		}
	})

	t.Run("a repeated reference with no constraint gets no join table", func(t *testing.T) {
		rack := tables["Rack"]
		if c := col(t, rack, "authors"); c == nil || !c.List {
			t.Fatalf("authors is not a list column: %+v", c)
		}
		for name := range tables {
			if strings.Contains(name, "Author") && name != "Author" {
				t.Errorf("join table %s was synthesized", name)
			}
		}
		if len(rack.SoftReferences) != 1 || rack.SoftReferences[0].Column != "authors" {
			t.Errorf("SoftReferences = %+v", rack.SoftReferences)
		}
	})

	t.Run("a self-relation is named on both sides", func(t *testing.T) {
		if len(shelf.ForeignKeys) != 1 || shelf.ForeignKeys[0].RelationName == "" {
			t.Fatalf("self FK = %+v, want a relation name", shelf.ForeignKeys)
		}
		named := false
		for _, hm := range shelf.HasMany {
			if hm.Model == "Shelf" && hm.RelationName == shelf.ForeignKeys[0].RelationName {
				named = true
			}
		}
		if !named {
			t.Errorf("the back-relation does not carry the relation name")
		}
	})
}
