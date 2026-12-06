package main

import (
	"testing"

	"github.com/fiatjaf/eventstore/badger"
	"github.com/fiatjaf/eventstore/lmdb"
)

// The database handles must come from the loaded config. As package vars they
// were built before main read .env, so LMDB_MAPSIZE and DB_ENGINE were ignored:
// every LMDB file got the default map (~256 GiB) and DB_ENGINE=badger opened LMDB.
func TestDBBackendsUseLoadedConfig(t *testing.T) {
	saved := config
	t.Cleanup(func() { config = saved; initDBBackends() })

	config.DBEngine = "lmdb"
	config.LmdbMapSize = 10 << 30
	initDBBackends()
	if len(dbs) != 5 {
		t.Fatalf("dbs has %d entries, want 5", len(dbs))
	}
	for name, db := range dbs {
		l, ok := db.(*lmdb.LMDBBackend)
		if !ok {
			t.Fatalf("%s: got %T, want *lmdb.LMDBBackend", name, db)
		}
		if l.MapSize != 10<<30 {
			t.Fatalf("%s: MapSize %d, want %d (LMDB_MAPSIZE ignored)", name, l.MapSize, int64(10<<30))
		}
	}
	if dbs["private"] != privateDB || dbs["chat"] != chatDB || dbs["outbox"] != outboxDB ||
		dbs["inbox"] != inboxDB || dbs["blossom"] != blossomDB {
		t.Fatal("dbs map and the package database vars point at different handles")
	}

	config.DBEngine = "badger"
	initDBBackends()
	if _, ok := outboxDB.(*badger.BadgerBackend); !ok {
		t.Fatalf("DB_ENGINE=badger: outbox is %T, want *badger.BadgerBackend", outboxDB)
	}
}
