//go:build e2e

package configsource

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"sync"
	"testing"

	"github.com/lib/pq"
	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/lib/config"
	"github.com/authgear/authgear-server/pkg/lib/infra/db"
	"github.com/authgear/authgear-server/pkg/lib/infra/db/globaldb"
	"github.com/authgear/authgear-server/pkg/util/checksum"
	"github.com/authgear/authgear-server/pkg/util/clock"
	"github.com/authgear/authgear-server/pkg/util/resource"
)

// TestE2EUpdateDatabaseSourceConflict runs against the database of the e2e
// environment. It is run by the go_test step in
// e2e/tests/portal/config_source_update_conflict.test.yaml.
func TestE2EUpdateDatabaseSourceConflict(t *testing.T) {
	dbURL := os.Getenv("DATABASE_URL")
	dbSchema := os.Getenv("DATABASE_SCHEMA")
	if dbURL == "" || dbSchema == "" {
		t.Fatal("DATABASE_URL and DATABASE_SCHEMA must be set, see e2e/.env")
	}

	creds := &config.GlobalDatabaseCredentialsEnvironmentConfig{DatabaseURL: dbURL, DatabaseSchema: dbSchema}
	dbEnv := config.NewDefaultDatabaseEnvironmentConfig()
	sqlBuilder := globaldb.NewSQLBuilder(creds)
	src := &Database{
		Clock:                    clock.NewSystemClock(),
		ConfigSourceStoreFactory: NewConfigSourceStoreStoreFactory(sqlBuilder),
		DatabaseHandleFactory:    NewDatabaseHandleFactory(db.NewPool(), creds, dbEnv),
		DatabaseCredentials:      creds,
		DatabaseConfig:           dbEnv,
	}

	Convey("UpdateDatabaseSource against the e2e database", t, func() {
		ctx := context.Background()
		appID := randomAppID(t)
		original := []byte("id: " + appID + "\n")
		So(src.CreateDatabaseSource(ctx, appID, map[string][]byte{AuthgearYAML: original}, ""), ShouldBeNil)
		t.Cleanup(func() { deleteDatabaseSource(t, dbURL, dbSchema, appID) })

		expected := map[string]string{AuthgearYAML: checksum.CRC32IEEEInHex(original)}
		update := func(data string) error {
			return src.UpdateDatabaseSource(ctx, appID, []*resource.ResourceFile{
				{Location: resource.Location{Path: AuthgearYAML}, Data: []byte(data)},
			}, expected)
		}

		Convey("of two concurrent updates based on the same file, exactly one is written", func() {
			var wg sync.WaitGroup
			errs := make([]error, 2)
			for i := range errs {
				wg.Add(1)
				go func() {
					defer wg.Done()
					errs[i] = update(fmt.Sprintf("id: %s\n# writer %d\n", appID, i))
				}()
			}
			wg.Wait()

			var written, conflicted int
			for _, err := range errs {
				switch {
				case err == nil:
					written++
				case errors.Is(err, ErrResourceUpdateConflict):
					conflicted++
				default:
					t.Fatal(err)
				}
			}
			So(written, ShouldEqual, 1)
			So(conflicted, ShouldEqual, 1)
		})

		Convey("an update based on a file that has since changed is rejected", func() {
			So(update("id: "+appID+"\n# first\n"), ShouldBeNil)
			err := update("id: " + appID + "\n# second\n")
			So(errors.Is(err, ErrResourceUpdateConflict), ShouldBeTrue)
		})
	})
}

func randomAppID(t *testing.T) string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return "e2e-conflict-" + hex.EncodeToString(b)
}

func deleteDatabaseSource(t *testing.T, dbURL string, dbSchema string, appID string) {
	conn, err := sql.Open("postgres", dbURL)
	if err != nil {
		t.Error(err)
		return
	}
	defer conn.Close()
	query := fmt.Sprintf("DELETE FROM %s._portal_config_source WHERE app_id = $1", pq.QuoteIdentifier(dbSchema))
	if _, err := conn.Exec(query, appID); err != nil {
		t.Error(err)
	}
}
