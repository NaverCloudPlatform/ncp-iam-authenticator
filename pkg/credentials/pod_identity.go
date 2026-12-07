package credentials

import (
	"github.com/NaverCloudPlatform/ncloud-sdk-go-v2/ncloud"
	sdkcredentials "github.com/NaverCloudPlatform/ncloud-sdk-go-v2/ncloud/credentials"
	"github.com/NaverCloudPlatform/ncp-iam-authenticator/pkg/constants"
	"github.com/NaverCloudPlatform/ncp-iam-authenticator/pkg/utils"
	"github.com/pkg/errors"
	"os"
)

var podIdentityProvider sdkcredentials.Provider = &sdkcredentials.PodIdentityProvider{}

// PodIdentityConfigured reports whether the pod is meant to use pod identity, as ncloud-sdk-go-v2 decides it
func PodIdentityConfigured() bool {
	return !utils.IsEmptyString(os.Getenv(constants.PodIdentityTokenFileEnv)) ||
		!utils.IsEmptyString(os.Getenv(constants.PodIdentityAPIEndpointEnv))
}

// NewCredentialFromPodIdentity exchanges the ServiceAccount token for temporary credentials
func NewCredentialFromPodIdentity() (*Config, error) {
	value, err := podIdentityProvider.Retrieve()
	if err != nil {
		return nil, errors.Wrap(err, "failed to get pod identity credentials")
	}

	if utils.IsEmptyString(value.AccessKey) || utils.IsEmptyString(value.SecretKey) {
		return nil, errors.New("pod identity returned empty credentials")
	}

	return &Config{
		APIKey: &ncloud.APIKey{
			AccessKey: value.AccessKey,
			SecretKey: value.SecretKey,
		},
		ApiUrl:     os.Getenv(constants.ApiGwUrlEnv),
		Expiration: value.Expiration,
	}, nil
}

func configFileExists(configPath string) bool {
	_, err := os.Stat(configPath)
	return err == nil
}
