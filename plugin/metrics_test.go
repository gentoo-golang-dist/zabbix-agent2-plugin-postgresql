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
	"fmt"
	"reflect"
	"strings"
	"testing"

	"golang.zabbix.com/sdk/metric"
)

const (
	cacheModeTestSession = "Test"
	invalidCacheMode     = "invalid"
)

func Test_getParameters(t *testing.T) {
	type args struct {
		additional *additionalParam
	}
	tests := []struct {
		name string
		args args
		want []*metric.Param
	}{
		{
			"common parameters",
			args{nil},
			[]*metric.Param{
				paramURI,
				paramUsername,
				paramPassword,
				paramDatabase,
				paramTLSConnect,
				paramTLSCaFile,
				paramTLSCertFile,
				paramTLSKeyFile,
				paramCacheMode,
			},
		},
		{
			"empty additions map",
			args{&additionalParam{}},
			[]*metric.Param{
				paramURI,
				paramUsername,
				paramPassword,
				paramDatabase,
				paramTLSConnect,
				paramTLSCaFile,
				paramTLSCertFile,
				paramTLSKeyFile,
				paramCacheMode,
			},
		},
		{
			"with additional parameter",
			args{
				&additionalParam{
					param:    metric.NewParam("test", "Foo bar."),
					position: 4,
				},
			},
			[]*metric.Param{
				paramURI,
				paramUsername,
				paramPassword,
				paramDatabase,
				metric.NewParam("test", "Foo bar."),
				paramTLSConnect,
				paramTLSCaFile,
				paramTLSCertFile,
				paramTLSKeyFile,
				paramCacheMode,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := getParameters(tt.args.additional); !reflect.DeepEqual(got, tt.want) {
				var gotString, wantString string

				for _, v := range got {
					gotString = fmt.Sprintf("%s %+v", gotString, v)
				}

				for _, v := range tt.want {
					wantString = fmt.Sprintf("%s %+v", wantString, v)
				}

				t.Errorf("getParameters() = %v,\n want %v", strings.TrimSpace(gotString), strings.TrimSpace(wantString))
			}
		})
	}
}

func TestCacheModeValues(t *testing.T) {
	t.Parallel()

	type args struct {
		mode string
	}

	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			"+valid",
			args{
				"",
			},
			cacheModeCacheStatement,
			false,
		},
		{
			"+cacheStatement",
			args{
				cacheModeCacheStatement,
			},
			cacheModeCacheStatement,
			false,
		},
		{
			"+cacheDescribe",
			args{
				cacheModeCacheDescribe,
			},
			cacheModeCacheDescribe,
			false,
		},
		{
			"+prepareLegacy",
			args{
				cacheModePrepareLegacy,
			},
			cacheModePrepareLegacy,
			false,
		},
		{
			"+describeLegacy",
			args{
				cacheModeDescribeLegacy,
			},
			cacheModeDescribeLegacy,
			false,
		},
		{
			"-invalid",
			args{
				invalidCacheMode,
			},
			"",
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			params, err := evalCacheMode(tt.args.mode)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Metric.EvalParams() error = %v, wantErr %v", err, tt.wantErr)
			}

			if tt.wantErr {
				return
			}

			got := params[cacheModeParam]
			if got != tt.want {
				t.Fatalf("Metric.EvalParams() CacheMode = %q, want %q", got, tt.want)
			}
		})
	}
}

func evalCacheMode(mode string) (map[string]string, error) {
	session := Session{
		URI:         "",
		User:        "",
		Password:    "",
		Database:    "",
		TLSConnect:  "",
		TLSCAFile:   "",
		TLSCertFile: "",
		TLSKeyFile:  "",
		CacheMode:   mode,
	}

	params, _, _, err := metrics[keyPing].EvalParams(
		[]string{cacheModeTestSession},
		map[string]Session{cacheModeTestSession: session},
	)

	return params, err
}
