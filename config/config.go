package config

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/librespeed/speedtest-go/internal/clientip"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type Config struct {
	BindAddress       string `mapstructure:"bind_address"`
	Port              string `mapstructure:"listen_port"`
	BaseURL           string `mapstructure:"url_base"`
	ProxyProtocolPort string `mapstructure:"proxyprotocol_port"`

	ClientIP clientip.Resolver `mapstructure:"-"`

	StatsPassword string `mapstructure:"statistics_password"`
	RedactIP      bool   `mapstructure:"redact_ip_addresses"`

	AssetsPath string `mapstructure:"assets_path"`

	IPLookupURL string `mapstructure:"ip_lookup_url"`

	DatabaseType     string `mapstructure:"database_type"`
	DatabaseHostname string `mapstructure:"database_hostname"`
	DatabaseName     string `mapstructure:"database_name"`
	DatabaseUsername string `mapstructure:"database_username"`
	DatabasePassword string `mapstructure:"database_password"`

	DatabaseFile string `mapstructure:"database_file"`
	DatabasePort string `mapstructure:"database_port"`

	EnableTLS   bool   `mapstructure:"enable_tls"`
	TLSCertFile string `mapstructure:"tls_cert_file"`
	TLSKeyFile  string `mapstructure:"tls_key_file"`
}

// IPLookupPlaceholder is replaced with the client's IP in ip_lookup_url.
const IPLookupPlaceholder = "{ip}"

// SourceURL is where the source code and the releases are.
const SourceURL = "https://github.com/sprytnyk/speedtest-go"

// Version is the running build's version, which main sets from its own,
// e.g. "4.1.0", "4.1.0-2-g1e02090" between releases, or "dev". The Docker
// image gets the tag itself, with its "v": "v4.1.0".
var Version = "dev"

// releaseVersion matches a version that is a release, with or without the
// tag's "v", as opposed to a build between releases or a dev build.
var releaseVersion = regexp.MustCompile(`^v?(\d+\.\d+\.\d+)$`)

// VersionLabel is the version as the pages show it, with a "v" before a
// number like the release tags have.
func VersionLabel() string {
	if Version != "" && Version[0] >= '0' && Version[0] <= '9' {
		return "v" + Version
	}
	return Version
}

// ReleaseURL is the page of the running release, or "" for a build that is
// not one.
func ReleaseURL() string {
	m := releaseVersion.FindStringSubmatch(Version)
	if m == nil {
		return ""
	}
	return SourceURL + "/releases/tag/v" + m[1]
}

var (
	configFile   string
	loadedConfig *Config
)

func init() {
	// every key needs a default, otherwise viper ignores SPEEDTEST_* env vars
	// for keys that are missing from the config file
	viper.SetDefault("bind_address", "")
	viper.SetDefault("listen_port", "8989")
	viper.SetDefault("url_base", "")
	viper.SetDefault("proxyprotocol_port", "0")
	viper.SetDefault("trusted_proxies", []string{})
	viper.SetDefault("trusted_proxy_header", "X-Forwarded-For")
	viper.SetDefault("statistics_password", "PASSWORD")
	viper.SetDefault("redact_ip_addresses", false)
	viper.SetDefault("assets_path", "")
	viper.SetDefault("ip_lookup_url", "") // no lookups unless settings.toml or the environment names an API
	viper.SetDefault("database_type", "postgresql")
	viper.SetDefault("database_hostname", "localhost")
	viper.SetDefault("database_name", "speedtest")
	viper.SetDefault("database_username", "postgres")
	viper.SetDefault("database_password", "")
	viper.SetDefault("database_file", "speedtest.db")
	viper.SetDefault("database_port", "")
	viper.SetDefault("enable_tls", false)
	viper.SetDefault("tls_cert_file", "")
	viper.SetDefault("tls_key_file", "")

	viper.SetConfigName("settings")
	viper.AddConfigPath(".")
}

func Load(configPath string) Config {
	var conf Config

	configFile = configPath
	viper.SetConfigFile(configPath)
	viper.SetEnvPrefix("speedtest")
	viper.AutomaticEnv()
	if err := viper.ReadInConfig(); err != nil {
		var notFound viper.ConfigFileNotFoundError
		if configPath != "" || !errors.As(err, &notFound) {
			log.Fatalf("Error reading config: %s", err)
		}
		log.Warnf("No settings.toml found, using defaults and environment variables")
	}

	if err := viper.Unmarshal(&conf); err != nil {
		log.Fatalf("Error parsing config: %s", err)
	}

	var proxies []string
	if err := viper.UnmarshalKey("trusted_proxies", &proxies); err != nil {
		log.Fatalf("Error parsing trusted_proxies: %s", err)
	}
	resolver, err := clientip.New(proxies, viper.GetString("trusted_proxy_header"))
	if err != nil {
		log.Fatalf("Error parsing config: %s", err)
	}
	conf.ClientIP = resolver

	// ID obfuscation was removed: test IDs are random, so it only hid part of
	// the test's time, which the JSON result shows anyway
	if viper.GetBool("enable_id_obfuscation") {
		log.Warnf("enable_id_obfuscation is no longer supported and is ignored; test IDs are not obfuscated")
	}

	if conf.IPLookupURL != "" {
		if !strings.Contains(conf.IPLookupURL, IPLookupPlaceholder) {
			log.Fatalf("ip_lookup_url must contain the %s placeholder: %s", IPLookupPlaceholder, conf.IPLookupURL)
		}
		if u, err := url.Parse(conf.IPLookupURL); err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			log.Fatalf("ip_lookup_url must be an absolute http(s) URL: %s", conf.IPLookupURL)
		}
	}

	loadedConfig = &conf

	return conf
}

func LoadedConfig() *Config {
	if loadedConfig == nil {
		Load(configFile)
	}
	return loadedConfig
}
