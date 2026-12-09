package types

import "testing"

// TestRelationalizable covers the message-classification rule that decides
// whether a message-typed field becomes a related table (PK + FK) or keeps a
// scalar / JSON mapping. Well-known scalar types and the freeform google.protobuf
// wrappers stay; every other message — imported value types and user-defined
// nested messages alike — is relationalized.
func TestRelationalizable(t *testing.T) {
	cases := map[string]bool{
		// Native single-column mappings stay scalar (not a table).
		"google.protobuf.Timestamp":   false,
		"google.protobuf.Duration":    false,
		"google.protobuf.Int64Value":  false,
		"google.protobuf.StringValue": false,
		"google.protobuf.FieldMask":   false,
		"google.type.Date":            false,
		"google.type.LatLng":          false,
		// Freeform / type-erased wrappers stay a single JSON column (not a table).
		"google.protobuf.Struct":    false,
		"google.protobuf.Value":     false,
		"google.protobuf.ListValue": false,
		"google.protobuf.Any":       false,
		"google.protobuf.Empty":     false,
		// Imported value types relationalize into their own table.
		"google.type.Money":         true,
		"google.type.PostalAddress": true,
		"google.type.PhoneNumber":   true,
		// User-defined nested messages relationalize too.
		"example.v1.CustomMessage": true,
	}
	for in, want := range cases {
		if got := Relationalizable(in); got != want {
			t.Errorf("Relationalizable(%q) = %v, want %v", in, got, want)
		}
	}
}

func TestParseProvider(t *testing.T) {
	for _, s := range []string{"", "postgres", "postgresql"} {
		if p, err := ParseProvider(s); err != nil || p != Postgres {
			t.Errorf("ParseProvider(%q) = (%v, %v), want Postgres", s, p, err)
		}
	}
	for _, s := range []string{"mongodb", "mongo"} {
		if p, err := ParseProvider(s); err != nil || p != MongoDB {
			t.Errorf("ParseProvider(%q) = (%v, %v), want MongoDB", s, p, err)
		}
	}
	for _, s := range []string{"evm", "ethereum"} {
		if p, err := ParseProvider(s); err != nil || p != EVM {
			t.Errorf("ParseProvider(%q) = (%v, %v), want EVM", s, p, err)
		}
	}
	for in, want := range map[string]Provider{
		"mysql": MySQL, "mariadb": MySQL,
		"sqlite": SQLite, "sqlite3": SQLite,
		"d1":          D1,
		"redis":       Redis,
		"tauri_store": TauriStore, "tauri-store": TauriStore,
	} {
		if p, err := ParseProvider(in); err != nil || p != want {
			t.Errorf("ParseProvider(%q) = (%v, %v), want %v", in, p, err, want)
		}
	}
	if _, err := ParseProvider("oracle"); err == nil {
		t.Error("ParseProvider(oracle): want error, got nil")
	}
}

func TestProviderRelational(t *testing.T) {
	for p, want := range map[Provider]bool{
		Postgres: true, MySQL: true, SQLite: true, D1: true,
		MongoDB: false, Redis: false, TauriStore: false, EVM: false,
	} {
		if got := p.Relational(); got != want {
			t.Errorf("%s.Relational() = %v, want %v", p, got, want)
		}
	}
}
