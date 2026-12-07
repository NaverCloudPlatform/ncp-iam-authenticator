package credentials

import (
	"github.com/NaverCloudPlatform/ncloud-sdk-go-v2/ncloud"
	sdkcredentials "github.com/NaverCloudPlatform/ncloud-sdk-go-v2/ncloud/credentials"
	"github.com/NaverCloudPlatform/ncp-iam-authenticator/pkg/constants"
	"github.com/pkg/errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

type fakeProvider struct {
	value sdkcredentials.Value
	err   error
}

func (p *fakeProvider) Retrieve() (sdkcredentials.Value, error) {
	return p.value, p.err
}

func (p *fakeProvider) Name() string {
	return "fakeProvider"
}

func TestNewCredentialConfig_PodIdentity(t *testing.T) {
	expiration := time.Date(2026, 12, 7, 13, 0, 0, 0, time.UTC)
	podIdentity := &fakeProvider{
		value: sdkcredentials.Value{AccessKey: "pod-access", SecretKey: "pod-secret", Expiration: expiration},
	}
	configFile := "[DEFAULT]\n" +
		"ncloud_access_key_id = file-access\n" +
		"ncloud_secret_access_key = file-secret\n" +
		"ncloud_api_url = https://file-api-url.test\n"

	type fields struct {
		env        map[string]string
		configFile string
		provider   sdkcredentials.Provider
	}
	type args struct {
		profile string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		want    *Config
		wantErr bool
	}{
		{
			"env credential is used before pod identity",
			fields{
				env: map[string]string{
					constants.AccessKeyIdEnv:     "env-access",
					constants.SecretAccessKeyEnv: "env-secret",
					constants.ApiGwUrlEnv:        "https://env-api-url.test",
				},
				provider: podIdentity,
			},
			args{},
			&Config{
				APIKey: &ncloud.APIKey{AccessKey: "env-access", SecretKey: "env-secret"},
				ApiUrl: "https://env-api-url.test",
			},
			false,
		},
		{
			"config file is used before pod identity",
			fields{configFile: configFile, provider: podIdentity},
			args{},
			&Config{
				APIKey: &ncloud.APIKey{AccessKey: "file-access", SecretKey: "file-secret"},
				ApiUrl: "https://file-api-url.test",
			},
			false,
		},
		{
			"pod identity when config file does not exist",
			fields{provider: podIdentity},
			args{},
			&Config{
				APIKey:     &ncloud.APIKey{AccessKey: "pod-access", SecretKey: "pod-secret"},
				Expiration: expiration,
			},
			false,
		},
		{
			"pod identity when config file has no credential for profile",
			fields{configFile: configFile, provider: podIdentity},
			args{profile: "dev"},
			&Config{
				APIKey:     &ncloud.APIKey{AccessKey: "pod-access", SecretKey: "pod-secret"},
				Expiration: expiration,
			},
			false,
		},
		{
			"pod identity when env credential is incomplete",
			fields{
				env: map[string]string{
					constants.AccessKeyIdEnv: "env-access",
					constants.ApiGwUrlEnv:    "https://env-api-url.test",
				},
				provider: podIdentity,
			},
			args{},
			&Config{
				APIKey:     &ncloud.APIKey{AccessKey: "pod-access", SecretKey: "pod-secret"},
				ApiUrl:     "https://env-api-url.test",
				Expiration: expiration,
			},
			false,
		},
		{
			"pod identity with only the endpoint set does not fall back to the prompt",
			fields{
				env:      map[string]string{constants.PodIdentityTokenFileEnv: ""},
				provider: &fakeProvider{err: errors.New("NCLOUD_POD_IDENTITY_TOKEN_FILE not found in environment")},
			},
			args{},
			nil,
			true,
		},
		{
			"pod identity exchange fails",
			fields{provider: &fakeProvider{err: errors.New("403 NoAssociation")}},
			args{},
			nil,
			true,
		},
		{
			"pod identity returns empty credentials",
			fields{provider: &fakeProvider{}},
			args{},
			nil,
			true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			env := map[string]string{
				constants.AccessKeyIdEnv:            "",
				constants.AccessKeyEnv:              "",
				constants.SecretAccessKeyEnv:        "",
				constants.SecretKeyEnv:              "",
				constants.ApiGwUrlEnv:               "",
				constants.PodIdentityTokenFileEnv:   "/var/run/secrets/nks.ncloud.com/pod-identity/token",
				constants.PodIdentityAPIEndpointEnv: "https://pod-identity-endpoint.test",
			}
			for k, v := range tt.fields.env {
				env[k] = v
			}
			for k, v := range env {
				t.Setenv(k, v)
			}

			original := podIdentityProvider
			podIdentityProvider = tt.fields.provider
			t.Cleanup(func() { podIdentityProvider = original })

			configPath := filepath.Join(t.TempDir(), "configure")
			if tt.fields.configFile != "" {
				if err := os.WriteFile(configPath, []byte(tt.fields.configFile), 0600); err != nil {
					t.Fatal(err)
				}
			}

			got, err := NewCredentialConfig(configPath, tt.args.profile)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCredentialConfig() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewCredentialConfig() = %+v, want %+v", got, tt.want)
			}
			if tt.fields.configFile == "" {
				if _, err := os.Stat(configPath); !os.IsNotExist(err) {
					t.Errorf("NewCredentialConfig() created %v, want no config file", configPath)
				}
			}
		})
	}
}
