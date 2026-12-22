package client_test

import (
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/stretchr/testify/require"

	apiTypes "github.com/oasisprotocol/nexus/api/v1/types"
	cmdAnalyzer "github.com/oasisprotocol/nexus/cmd/analyzer"
	"github.com/oasisprotocol/nexus/common"
	"github.com/oasisprotocol/nexus/config"
	"github.com/oasisprotocol/nexus/log"
	"github.com/oasisprotocol/nexus/storage/client"
	"github.com/oasisprotocol/nexus/storage/postgres/testutil"
	"github.com/oasisprotocol/nexus/tests"
)

func TestRuntimeRoflAppsWithoutAdmin(t *testing.T) {
	tests.SkipIfShort(t)
	db := testutil.NewTestClient(t)
	defer db.Close()

	ctx := context.Background()
	require.NoError(t, db.Wipe(ctx), "failed to wipe database")
	require.NoError(t, cmdAnalyzer.RunMigrations(os.Getenv("CI_TEST_CONN_STRING")), "failed to run migrations")

	const (
		appWithAdmin    = "rofl1qp55evqls4qg6cjw5fnlv4al9ptc0fsakvxvd9uw"
		appWithoutAdmin = "rofl1qzqn8k7nq7lgrz08jcsynhdel5n27x2ryyalsqf6"
		admin           = "oasis1qpwaggvmhwq5uk40clase3knt655nn2tdy39nz2f"
	)
	for _, app := range []struct {
		id    string
		admin *string
	}{
		{appWithAdmin, common.Ptr(admin)},
		// An app without an admin can no longer be updated.
		{appWithoutAdmin, nil},
	} {
		_, err := db.Exec(ctx, `
			INSERT INTO chain.rofl_apps (runtime, id, admin, stake, policy, sek, metadata, secrets, last_queued_round, last_processed_round)
			VALUES ('sapphire', $1, $2, 0, '{}', '', '{}', '{}', 1, 1)
		`, app.id, app.admin)
		require.NoError(t, err, "failed to insert app", "id", app.id)
	}

	logger, err := log.NewLogger("client-test", os.Stdout, log.FmtJSON, log.LevelError)
	require.NoError(t, err, "log.NewLogger")
	c, err := client.NewStorageClient(&config.ServerConfig{Source: &config.SourceConfig{}}, db, nil, nil, logger)
	require.NoError(t, err, "client.NewStorageClient")

	params := apiTypes.GetRuntimeRoflAppsParams{Limit: common.Ptr(uint64(10)), Offset: common.Ptr(uint64(0))}

	// The list includes both apps.
	list, err := c.RuntimeRoflApps(ctx, common.RuntimeSapphire, params, nil)
	require.NoError(t, err, "listing apps")
	require.Len(t, list.RoflApps, 2)
	admins := map[string]*string{}
	for _, app := range list.RoflApps {
		admins[app.Id] = app.Admin
	}
	require.Equal(t, common.Ptr(admin), admins[appWithAdmin])
	require.Nil(t, admins[appWithoutAdmin])

	// A single app without an admin is returned without the admin field.
	one, err := c.RuntimeRoflApps(ctx, common.RuntimeSapphire, params, common.Ptr(appWithoutAdmin))
	require.NoError(t, err, "fetching app without admin")
	require.Len(t, one.RoflApps, 1)
	require.Nil(t, one.RoflApps[0].Admin)
	body, err := json.Marshal(one.RoflApps[0])
	require.NoError(t, err)
	require.NotContains(t, string(body), `"admin":`)
}
