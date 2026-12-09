package schema

// model.go holds the table-level IR: a Table (one proto resource message), its
// Columns, and the relation records (ForeignKey, HasManyRef, Index) that wire
// tables together. The database/schema/enum types live in schema.go.

import "google.golang.org/protobuf/reflect/protoreflect"

// Table maps one proto message (carrying google.api.resource) to one DB table.
type Table struct {
	// Name is the snake_case plural table name; overridable via a StructureReader's
	// TableStructure.Table.
	Name string

	// Comment is the proto message's leading comment, normalized for embedding in
	// generated output. Stripped of // markers and trimmed to a single line.
	Comment string

	// ModelName is the singular Go/Prisma model name derived from the proto message
	// simple name. "bookstore.v1.Author" → "Author". Always PascalCase. Qualified
	// with a schema-domain prefix on a cross-schema name collision so it stays
	// globally unique (Prisma model names occupy one namespace per database).
	ModelName string

	// LocalName is the bare, schema-local model name (the proto message simple
	// name), never qualified for global uniqueness. Schema-namespaced targets
	// (GORM, SQL) render this so a name that the @@schema / Go package
	// already disambiguates isn't redundantly prefixed (a "Location" shared by two
	// schemas stays "Location", not "CalendarLocation"). Prisma uses ModelName.
	LocalName string

	// PKColumn is the name of the primary key column resolved during build.
	// Referenced by FK resolution to emit correct REFERENCES clauses.
	PKColumn string

	// ProtoMessage is the fully qualified proto message name for diagnostics.
	ProtoMessage string

	// SourceFile is the proto file base name this table came from ("bookstore"
	// for bookstore/v1/bookstore.proto). Drives fragment file splitting:
	// <db>/<schema>/<SourceFile>.<provider>.prisma.
	SourceFile string

	// SourceProto is the full proto import path ("bookstore/v1/bookstore.proto"),
	// shown on the generated-file banner's source line.
	SourceProto string

	// SourceDir is the proto file's directory with the version segment dropped
	// ("store/apps/.../calendar/v1/event.proto" → "store/apps/.../calendar"),
	// driving the mirrored output path so the Prisma tree matches the proto tree.
	SourceDir string

	// PgSchema is the postgres schema this table is placed in. Lets one proto
	// file contribute models to several schemas (per-table @@schema override).
	PgSchema string

	// Source is the proto message descriptor this table was built from — a generic
	// provenance handle a generator's enrichment pass uses to read its own
	// message-level options (e.g. web3.v1.table) without protokit knowing those
	// options exist. Nil for synthesized tables (many-to-many join tables) that
	// map to no message.
	Source protoreflect.MessageDescriptor

	// Node is the table's facet key: the fully-qualified name of the message it
	// was built from ("bookstore.v1.Author"). Use it with protokit.Facet to read
	// a generator's own message-level options off the IR.
	//
	// It is derived from the descriptor, never from Name — an explicit table-name
	// override, the de-stuttering pass, or a global-namespace qualification all
	// change Name, and a facet lookup must survive every one of them. Empty for
	// synthesized tables, which carry no annotation. Unlike Source, it
	// serializes.
	Node NodeID

	// Access is the on-chain access-control model ("", "ownable",
	// "per_record_owner"), set by the web3 enrichment pass from web3.v1.table.access.
	// Consumed by the chain targets (solidity); the relational targets ignore it.
	Access string

	// SchemaVersion is a deterministic fingerprint of the table's final column
	// layout (a 0x-prefixed 32-byte hash), set by the web3 enrichment pass after
	// relations resolve. The solidity contract exposes it as SCHEMA_VERSION so the
	// evm driver can refuse a contract whose storage layout has drifted from the
	// generated client — the immutable-storage counterpart of a migration check.
	SchemaVersion string

	// ValueObject marks a table materialized from an embedded message-typed field
	// (a relationalized value object like Money or PostalAddress) rather than a
	// google.api.resource. Such tables are leaves — nothing points back through
	// them — so the GORM target can safely emit a cross-schema belongs-to
	// association to one (and import its package) without risking an import cycle.
	ValueObject bool

	// Parents lists the parent resource variable names from the AIP resource
	// pattern ("users/{user}/events/{event}" → ["user"]), set by materializeParents.
	// Non-empty marks a nested resource, so an M2M join to it can capture the full
	// hierarchical key, not just the leaf id.
	Parents []string

	// ParentColumns holds, for each entry of Parents, the column storing that
	// parent's id: "<variable>_id" unless a StructureReader named an existing
	// column for it (ColumnStructure.Parent). Same length as Parents.
	ParentColumns []string

	// SkipPagingIndex leaves out the (parent, primary key) paging index, from
	// TableStructure.SkipPagingIndex.
	SkipPagingIndex bool

	// Join is set on a synthesized many-to-many join table (a repeated
	// google.api.resource_reference whose target is generated in the same
	// run): which field of which table it stores, and the columns that hold
	// each side. Nil for every other table. A target that persists the
	// repeated field -- writing a row per element, reading them back --
	// reads it from here.
	Join *Join

	Columns     []*Column
	Indexes     []*Index
	ForeignKeys []*ForeignKey
	HasMany     []*HasManyRef

	// ExternalForeignKeys are constraint-only foreign keys: the referencing
	// column keeps no association (no relation, no HasManyRef, its FKModel stays
	// empty), so a target stores it exactly as written. ForeignKey.Kind says why
	// each one has no relation:
	//
	//   - ReferenceCrossDatabase: the target is generated into another Database
	//     of the same build, and a target renders each Database on its own (one
	//     Prisma schema, one GORM registry) so it cannot name the other's model.
	//   - ReferenceDiscovered: the target is not generated in this run at all; it
	//     was found in a file the run only looks up (an import, or a reference
	//     image). See Options.References.
	//   - ReferenceLocal: the target is in this Database, but it resolved only by
	//     resource type. The model-name rule left such a column unresolved
	//     before, so it has always stored the full resource name; an association
	//     would make a target store the bare id instead.
	//
	// Every entry shares this Database's physical database (same provider, same
	// URL; ReferencedDatabase names the target's Database). A target that writes
	// DDL into the shared database (SQL, a migration step run after every
	// registry) renders them as plain FOREIGN KEY constraints; every other
	// target ignores them.
	ExternalForeignKeys []*ForeignKey

	// UnresolvedForeignKeys records each reference that became a soft FK — a
	// plain indexed column with no constraint — with Kind ReferenceUnresolved and
	// the reason in ForeignKey.Unresolved. Informational: nothing is rendered
	// from it.
	UnresolvedForeignKeys []*ForeignKey

	// SoftReferences records each google.api.resource_reference a
	// StructureReader kept from becoming a foreign key
	// (ColumnStructure.NoConstraint): Column, ReferencedType and
	// ReferencedModel are set, and ReferencedSchema, ReferencedTable and
	// ReferencedColumn once the target resolves in this Database. Its column
	// is a plain value with no FKModel; nothing renders a constraint, relation
	// or index from it. A target that knows references (a typed reference in a
	// repository) reads them here.
	SoftReferences []*ForeignKey
}

// Column maps one proto field to one database column.
type Column struct {
	// Name is the column identifier (snake_case). Overridable via a StructureReader's
	// ColumnStructure.Column.
	Name string

	// Comment is the proto field's leading comment, normalized for embedding.
	Comment string

	// Type is the neutral, target-agnostic type classified from the proto field.
	// Each generator maps it to its own type system. Enum fields set Type=TypeEnum
	// and Column.Enum.
	Type FieldType

	// List is true when the proto field is repeated (cardinality), kept separate
	// from Type so a repeated field keeps its element FieldType.
	List bool

	// Document is true for a message-typed field stored whole, as one JSON
	// value (Type is TypeJSON), because the generator's layout names its
	// message type a document (DocumentResolver) -- rather than normalized
	// into a table of its own. A repeated one is one JSON array. Targets
	// convert it with the message's own JSON form (protojson).
	Document bool

	// Enum points to the enum definition when the proto field is an enum kind.
	// Backends render their native enum reference instead of a projected Type.
	Enum *Enum

	// NotNull is true when the field carries REQUIRED or IDENTIFIER field_behavior.
	NotNull bool

	// PrimaryKey is true when the field carries IDENTIFIER field_behavior.
	PrimaryKey bool

	// Optional is the inverse of NotNull. When true, Go generators emit pointer
	// types (*string, *int32, …) so the zero value is distinguishable from absence.
	Optional bool

	// Unique is true when the orm enrichment pass reads orm.v1.column.unique = true.
	Unique bool

	// Default is a backend default expression. protokit sets it for a required enum
	// column (the first declared value, an AIP-126 convention); the orm enrichment
	// pass overrides it from orm.v1.column.default_value.
	Default string

	// Index is true when the orm enrichment pass reads orm.v1.column.index = true
	// (single-column index).
	Index bool

	// Generated names the value-generation strategy for synthesized PK columns:
	// "ulid" or "uuid". Empty for ordinary columns.
	Generated string

	// AutoCreate marks a synthesized created_at column (GORM autoCreateTime).
	AutoCreate bool

	// AutoUpdate marks a synthesized updated_at column
	// (Prisma @updatedAt, GORM autoUpdateTime).
	AutoUpdate bool

	// FKModel is the singular Go model name of the resource this column references.
	// Non-empty only when google.api.resource_reference is present on the field.
	// Example: "author_id" with ref to "bookstore.v1/Author" → FKModel = "Author".
	FKModel string

	// Source is the proto field descriptor this column was built from — a generic
	// provenance handle a generator's enrichment pass uses to read its own
	// field-level options (e.g. orm.v1.column) without protokit knowing those
	// options exist. Nil for synthesized columns (surrogate id, audit timestamps)
	// that map to no field.
	Source protoreflect.FieldDescriptor

	// Node is the column's facet key: the fully-qualified name of the field it was
	// built from ("bookstore.v1.Author.display_name"). Use it with protokit.Facet
	// to read a generator's own field-level options off the IR.
	//
	// Derived from the descriptor, never from Name, so a column-name override
	// cannot orphan the lookup. Empty for synthesized columns — the surrogate id,
	// audit timestamps, embed foreign keys, and oneof discriminators — which map
	// to no field and carry no annotation. Unlike Source, it serializes.
	Node NodeID
}

// HasManyRef records a back-reference from a parent table to a child table that
// holds a FK pointing back at the parent. Populated during the build second pass.
// Generators that need both sides of a relation (e.g. Prisma) consume this.
type HasManyRef struct {
	// Model is the child model name that owns the FK (e.g. "Book").
	Model string

	// Field is the snake_plural table name of the child, used to derive the
	// back-relation field name (e.g. "books" → Prisma: "books Book[]").
	Field string

	// ViaFK is the FK column name in the child table (snake_case, e.g. "author_id").
	// Each generator converts this to its own naming convention as needed.
	ViaFK string

	// RelationName matches the paired ForeignKey.RelationName, naming the relation
	// on the has-many side when a model pair has more than one relation. Empty
	// otherwise.
	RelationName string
}

// Index describes a multi-column index. protokit synthesizes an index for a
// foreign-key column; the orm enrichment pass adds those declared via
// orm.v1.table.indexes.
type Index struct {
	Name    string   // explicit name; auto-generated when empty
	Columns []string // snake_case column names in declaration order
	Unique  bool

	// AutoNamed is true when Name was generated (idx_<table>_<cols>) rather
	// than declared, so a target with its own default names can tell a name it
	// must keep from one it may replace.
	AutoNamed bool
}

// ForeignKey describes a column-level FK constraint inferred from
// google.api.resource_reference. ReferencedColumn is resolved in a second pass
// after all tables in the database are built.
type ForeignKey struct {
	Column           string // referencing column in this table
	ReferencedSchema string // schema of the target table (e.g. "bookstore_v1")
	ReferencedTable  string // target table name (e.g. "authors")
	ReferencedModel  string // singular Go model name (e.g. "Author")
	ReferencedColumn string // the target column the values match: its PK, or its AIP name (see ReferencedType)

	// ReferencedType is the AIP resource type a google.api.resource_reference
	// names ("library.v1/Book"). Resolution matches it against each table's
	// google.api.resource type before falling back to the model name, so a
	// target whose model name was qualified on a collision ("Resource" →
	// "ResourceResource") still resolves. Empty for parent and embed FKs.
	//
	// It also decides ReferencedColumn, which always matches the value the
	// column stores. A relation (the column has an association) stores the bare
	// id of a top-level target and references its PK; it stores the whole name
	// of a nested target (a leaf id cannot rebuild it). A constraint-only FK
	// (Table.ExternalForeignKeys) stores the value as written, the full resource
	// name (AIP-122). Those two reference the target's unique name column.
	ReferencedType string

	// ReferencedPattern is the parent's resource pattern for an FK materialized
	// from a nested resource pattern ("organizationalUnits/{organizational_unit}"
	// for "organizationalUnits/{organizational_unit}/holds/{hold}"). Resolution
	// matches it against each table's google.api.resource patterns when the
	// model name does not resolve. Empty for resource_reference and embed FKs.
	ReferencedPattern string

	// ReferencedDatabase names the Database holding the target. Set only on a
	// Table.ExternalForeignKeys entry; an ordinary FK's target is always in the
	// referencing table's own Database.
	ReferencedDatabase string

	// Kind is how the reference resolved: see ReferenceKind. Resolution sets it
	// on every foreign key; Table.ForeignKeys holds only ReferenceLocal ones.
	Kind ReferenceKind

	// Unresolved is why a ReferenceUnresolved foreign key has no target. Empty
	// for every other kind.
	Unresolved UnresolvedReason

	// ReferencedProto is the full proto message name of the target, set for
	// synthesized embed relations so resolution picks the exact table even when
	// several models share a simple name (e.g. a per-package "Media"). Empty for
	// resource_reference FKs, which resolve by model name.
	ReferencedProto string

	// OnDelete / OnUpdate are SQL referential actions ("CASCADE", "SET NULL", …)
	// from a StructureReader's ColumnStructure. Empty means database default.
	OnDelete string
	OnUpdate string

	// RelationName disambiguates multiple relations between the same two models.
	// Prisma requires a matching @relation("name") on both the belongs-to and the
	// has-many side when more than one relation connects a model pair. Empty when
	// the pair has a single relation (no name needed). Mirrored onto the paired
	// HasManyRef.RelationName.
	RelationName string
}

// Join describes the relation a synthesized join table stores: the repeated
// reference field Field of the table built from OwnerProto, one row per
// element.
type Join struct {
	// OwnerProto is the full proto name of the message carrying the repeated
	// field ("library.v1.Shelf").
	OwnerProto string

	// Field is the repeated field's proto name ("books"), and FieldNode its
	// facet key ("library.v1.Shelf.books").
	Field     string
	FieldNode NodeID

	// OwnerColumn is the join's foreign key to the owner's primary key
	// ("shelf_id").
	OwnerColumn string

	// TargetProto is the full proto name of the referenced message
	// ("library.v1.Book"), and TargetType its resource type
	// ("library.v1/Book").
	TargetProto string
	TargetType  string

	// TargetColumn is the join's foreign key to the target's primary key
	// ("book_id").
	TargetColumn string

	// NameColumn holds the target's full resource name ("book_name") when the
	// target is nested, so the element round-trips without the target's row;
	// "" for a top-level target, whose name is rebuilt from TargetColumn.
	NameColumn string
}
