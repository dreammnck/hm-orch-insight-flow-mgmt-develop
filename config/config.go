package config

import (
	"fmt"
	"log"
	"sync"

	"gitdev.devops.krungthai.com/starwolf/backend/common/codec"
	env "github.com/caarlos0/env/v11"
)

// Config is a struct that contains all configuration for the application
// NOTE: struct name should be in lowercase and field name should be in uppercase
// you can group the configuration by adding new struct
// Example:
//
//	type Config struct {
//			...
//			GCP gcp  // no need to add tag `env` for struct here.
//	}
//
// then create gcp struct with tag `env` for each field
//
//	type gcp struct {
//		ProjectID string `env:"GCP_PROJECT_ID"`
//	}
//
// you can add field without grouping them by adding new field with tag `env`
// Example:
//
//	type Config struct {
//		...
//		AppName string `env:"APP_NAME"`
//	}
type Config struct {
	Server                      Server
	AccessControl               AccessControl
	Header                      Header
	ServiceCoreAuth             string `env:"SERVICE_CORE_AUTH_URL,notEmpty"`
	ServiceCoreMember           string `env:"SERVICE_CORE_MEMBER_URL,notEmpty"`
	ServiceCoreOrganization     string `env:"SERVICE_CORE_ORGANIZATION_URL,notEmpty"`
	ServiceCoreResearch         string `env:"SERVICE_CORE_RESEARCH_URL,notEmpty"`
	ServiceCorePersona          string `env:"SERVICE_CORE_PERSONA_URL,notEmpty"`
	ServiceCoreReport           string `env:"SERVICE_CORE_REPORT_URL,notEmpty"`
	ServiceCoreInterviewSession string `env:"SERVICE_CORE_INTERVIEW_SESSION_URL,notEmpty"`
	ServiceCoreInterviewGroup   string `env:"SERVICE_CORE_INTERVIEW_GROUP_URL,notEmpty"`

	GCP GCP

	JWT     JWT
	Storage Storage
}

type Server struct {
	Hostname string `env:"HOSTNAME"`
	Port     string `env:"PORT,notEmpty"`
}

type AccessControl struct {
	AllowOrigin string `env:"ACCESS_CONTROL_ALLOW_ORIGIN"`
}

type Header struct {
	RefIDHeaderKey string `env:"REF_ID_HEADER_KEY,notEmpty"`
}

type JWT struct {
	Issuer    string `env:"JWT_ISSUER,notEmpty"`
	Audience  string `env:"JWT_AUDIENCE,notEmpty"`
	PublicKey string `env:"SECRET_JWT_PUBLIC_KEY,notEmpty"`
}

type Storage struct {
	BaseUrl string `env:"STORAGE_BASE_URL,notEmpty"`
	Bucket  string `env:"STORAGE_BUCKET,notEmpty"`
}

type GCP struct {
	ProjectID       string `env:"GCP_PROJECT_ID,notEmpty"`
	CredentialsJSON string `env:"GCP_CREDENTIALS_JSON,notEmpty"`
}

var once sync.Once
var config Config

func prefix(e string) string {
	if e == "" {
		return ""
	}

	return fmt.Sprintf("%s_", e)
}

func C(envPrefix string) Config {
	once.Do(func() {
		opts := env.Options{
			Prefix: prefix(envPrefix),
		}

		var err error
		config, err = parseEnv[Config](opts)
		if err != nil {
			log.Fatal(err)
		}

		base64Coder := codec.NewBase64Coder()
		rawJWTPublicKey, err := base64Coder.DecodeBase64(config.JWT.PublicKey)
		if err != nil {
			log.Fatal(err)
		}
		config.JWT.PublicKey = rawJWTPublicKey

		rawCredentialsJSON, err := base64Coder.DecodeBase64(config.GCP.CredentialsJSON)
		if err != nil {
			log.Fatal(err)
		}
		config.GCP.CredentialsJSON = rawCredentialsJSON
	})

	return config
}

// TODO: read config from xxx.yaml file that contains ${ENV} variable e.g. serviceDLTUrl: ${SERVICE_CORE_DLT_ACCOUNT_URL}
