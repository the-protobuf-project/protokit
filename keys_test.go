package protokit

import (
	"testing"

	"github.com/the-protobuf-project/protokit/schema"
	"github.com/the-protobuf-project/protokit/types"
)

// TestIDStrategyOf pins each datasource's default surrogate and that an
// explicit strategy, IDNone included, wins over it.
func TestIDStrategyOf(t *testing.T) {
	for _, c := range []struct {
		id       schema.IDStrategy
		provider types.Provider
		want     schema.IDStrategy
	}{
		{schema.IDUnspecified, types.Postgres, schema.IDULID},
		{schema.IDUnspecified, types.SQLite, schema.IDULID},
		{schema.IDUnspecified, types.TauriStore, schema.IDULID},
		{schema.IDUnspecified, types.EVM, schema.IDUnspecified},
		{schema.IDUUID, types.Postgres, schema.IDUUID},
		{schema.IDNone, types.Postgres, schema.IDNone},
		{schema.IDNone, types.TauriStore, schema.IDNone},
	} {
		if got := idStrategyOf(c.id, c.provider); got != c.want {
			t.Errorf("idStrategyOf(%v, %s) = %v, want %v", c.id, c.provider, got, c.want)
		}
	}
}

// TestApplyIDStrategyNone pins that IDNone synthesizes no id and leaves the
// IDENTIFIER the primary key.
func TestApplyIDStrategyNone(t *testing.T) {
	name := &schema.Column{Name: "name", PrimaryKey: true, NotNull: true}
	tbl := &schema.Table{Name: "snapshots", Columns: []*schema.Column{name}, PKColumn: "name"}
	applyIDStrategy(tbl, schema.IDNone)
	if len(tbl.Columns) != 1 || !name.PrimaryKey || name.Unique || tbl.PKColumn != "name" {
		t.Errorf("IDNone changed the table: columns %d, name pk=%v unique=%v, PKColumn %q",
			len(tbl.Columns), name.PrimaryKey, name.Unique, tbl.PKColumn)
	}
	applyIDStrategy(tbl, schema.IDULID)
	if tbl.PKColumn != "id" || name.PrimaryKey || !name.Unique {
		t.Errorf("IDULID: PKColumn %q, name pk=%v unique=%v", tbl.PKColumn, name.PrimaryKey, name.Unique)
	}
}
