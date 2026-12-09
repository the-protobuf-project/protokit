package protokit

// parent.go materializes the ownership hierarchy encoded in an AIP resource
// pattern into real foreign-key columns. A pattern like
// "users/{user}/events/{event}" means an Event is owned by a User, so protokit
// adds a user_id FK column → User: indexed by indexForeignKeys and resolved by
// resolveRelations (degrading to a soft FK when the parent lives outside this
// generation set). It cascades on delete, matching AIP parent→child ownership.

import (
	"strings"

	"google.golang.org/genproto/googleapis/api/annotations"

	"github.com/the-protobuf-project/protokit/naming"
	"github.com/the-protobuf-project/protokit/schema"
)

// materializeParents adds a FK column for every parent segment of the resource's
// pattern — all collection/{var} pairs except the final one, which names the
// resource itself. The variable is the singular parent ("{user}"), so the column
// is "<var>_id" referencing model PascalGo(var) ("User"). A pair whose column
// already exists (an explicit field or resource_reference covers that parent) is
// left untouched.
//
// A StructureReader may name an existing column as a parent's
// (ColumnStructure.Parent), for a column not called "<var>_id": that column is
// the parent column, and nothing is added for it. It keeps whatever foreign key
// its own resource_reference gives it.
func (ctx *buildCtx) materializeParents(t *schema.Table, res *annotations.ResourceDescriptor) {
	patterns := res.GetPattern()
	if len(patterns) == 0 {
		return
	}
	segs := strings.Split(patterns[0], "/")
	for i := 0; i < len(segs)/2-1; i++ {
		collection, variable := segs[2*i], strings.Trim(segs[2*i+1], "{}")
		if collection == "" || variable == "" {
			continue
		}
		// Record the parent regardless of whether its FK column already exists, so a
		// nested resource stays recognizable downstream (an M2M join to it captures
		// the full hierarchical key, not just the leaf id).
		t.Parents = append(t.Parents, variable)
		if mapped := ctx.parentColumn(t, variable); mapped != "" {
			t.ParentColumns = append(t.ParentColumns, mapped)
			continue
		}
		col := variable + "_id"
		t.ParentColumns = append(t.ParentColumns, col)
		if hasColumn(t, col) {
			continue
		}
		refModel := naming.PascalGo(variable)
		t.Columns = append(t.Columns, &schema.Column{
			Name:    col,
			Comment: "Parent reference to " + refModel + " (from the AIP resource pattern).",
			Type:    schema.TypeULID,
			NotNull: true,
			FKModel: refModel,
		})
		t.ForeignKeys = append(t.ForeignKeys, &schema.ForeignKey{
			Column:            col,
			ReferencedModel:   refModel,
			ReferencedPattern: strings.Join(segs[:2*i+2], "/"),
			OnDelete:          "CASCADE", // an owned child cascades from its parent
		})
	}
}

// parentColumn is the column of t a StructureReader named as the parent
// variable's (ColumnStructure.Parent), or "".
func (ctx *buildCtx) parentColumn(t *schema.Table, variable string) string {
	for _, c := range t.Columns {
		if c.Source != nil && ctx.columnOf(c.Source).Parent == variable {
			return c.Name
		}
	}
	return ""
}
