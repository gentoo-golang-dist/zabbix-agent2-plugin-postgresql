//go:build postgresql_tests
// +build postgresql_tests

/*
** Copyright (C) 2001-2026 Zabbix SIA
**
** This program is free software: you can redistribute it and/or modify it under the terms of
** the GNU Affero General Public License as published by the Free Software Foundation, version 3.
**
** This program is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY;
** without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
** See the GNU Affero General Public License for more details.
**
** You should have received a copy of the GNU Affero General Public License along with this program.
** If not, see <https://www.gnu.org/licenses/>.
**/

package plugin

import (
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/omeid/go-yarn"
	"golang.zabbix.com/sdk/log"
	"golang.zabbix.com/sdk/plugin"
)

var testParamDatabase = map[string]string{"Database": "postgres"}

var _ plugin.ContextProvider = testContext{}

// testContext provides the item context that Zabbix agent 2 passes to Export. It never expires.
type testContext struct{}

func (testContext) ClientID() uint64 {
	return 0
}

func (testContext) ItemID() uint64 {
	return 0
}

//nolint:ireturn // Implements plugin.ContextProvider.
func (testContext) Output() plugin.ResultWriter {
	return nil
}

func (testContext) Meta() *plugin.Meta {
	return nil
}

//nolint:ireturn // Implements plugin.ContextProvider.
func (testContext) GlobalRegexp() plugin.RegexpMatcher {
	return nil
}

func (testContext) Timeout() int {
	return plugin.DefaultPluginTimeout
}

func (testContext) LegacyTimeout() bool {
	return false
}

func (testContext) Delay() string {
	return ""
}

func (testContext) Deadline() (time.Time, bool) {
	return time.Time{}, false
}

func (testContext) Done() <-chan struct{} {
	return nil
}

func (testContext) Err() error {
	return nil
}

func (testContext) Value(_ any) any {
	return nil
}

// TestMain does the before and after setup
func TestMain(m *testing.M) {
	var code int

	_ = log.Open(log.Console, log.Debug, "", 0)

	log.Infof("[TestMain] Start connecting to PostgreSQL...")
	if err := createConnection(); err != nil {
		log.Infof("failed to create connection to PostgreSQL for tests")
		os.Exit(code)
	}
	// initialize plugin
	Impl.Init(Name)
	Impl.Configure(&plugin.GlobalOptions{Timeout: plugin.DefaultPluginTimeout}, nil)

	code = m.Run()
	if code != 0 {
		log.Critf("failed to run PostgreSQL tests")
		os.Exit(code)
	}
	log.Infof("[TestMain] Cleaning up...")
	os.Exit(code)
}

func TestPlugin_Start(t *testing.T) {
	t.Run("Connection manager must be initialized", func(t *testing.T) {
		Impl.Start()
		if Impl.connMgr == nil {
			t.Error("Connection manager is not initialized")
		}
	})
}

func TestPlugin_Export(t *testing.T) {
	pgAddr, pgUser, pgPwd, pgDb := getEnv()

	type args struct {
		key    string
		params []string
	}

	//Impl.Configure(&plugin.GlobalOptions{Timeout: 30}, nil)
	Impl.connMgr.queryStorage = yarn.NewFromMap(map[string]string{
		"TestQuery.sql": "SELECT $1::text AS res",
	})

	// The custom query key is disabled by default.
	customQueriesEnabled := Impl.options.CustomQueriesEnabled
	Impl.options.CustomQueriesEnabled = true

	t.Cleanup(func() { Impl.options.CustomQueriesEnabled = customQueriesEnabled })

	tests := []struct {
		name       string
		p          *Plugin
		args       args
		wantResult any
		wantErr    bool
	}{
		{
			"Check PG Ping",
			&Impl,
			args{keyPing, []string{pgAddr, pgUser, pgPwd}},
			pingOk,
			false,
		},
		{
			"Too many parameters",
			&Impl,
			args{keyPing, []string{"param1", "param2", "param3", "param4", "param5"}},
			nil,
			true,
		},
		{
			"Check wal handler",
			&Impl,
			args{keyWal, []string{pgAddr, pgUser, pgPwd}},
			nil,
			false,
		},
		{
			"Check custom queries handler. Should return 1 as text",
			&Impl,
			args{keyCustomQuery, []string{pgAddr, pgUser, pgPwd, pgDb, "TestQuery", "echo"}},
			"[{\"res\":\"echo\"}]",
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotResult, err := tt.p.Export(tt.args.key, tt.args.params, testContext{})
			if (err != nil) != tt.wantErr {
				t.Errorf("Plugin.Export() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(gotResult, tt.wantResult) && tt.args.key != keyWal {
				t.Errorf("Plugin.Export() = %v, want %v", gotResult, tt.wantResult)
			}
			if tt.args.key == keyWal && len(gotResult.(string)) == 0 {
				t.Errorf("Plugin.Export() result for keyPostgresWal length is 0")
			}
		})
	}

}

func TestPlugin_Stop(t *testing.T) {
	t.Run("Connection manager must be deinitialized", func(t *testing.T) {
		Impl.Stop()
		if Impl.connMgr != nil {
			t.Error("Connection manager is not deinitialized")
		}
	})
}
