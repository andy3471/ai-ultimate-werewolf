package bootstrap

import (
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/config"
)

// NormalizeEnvironment translates legacy Laravel PHP environment values that
// have no equivalent in the Go runtime before configuration is parsed.
func NormalizeEnvironment() {
	value, ok := os.LookupEnv("LOG_CHANNEL")
	if !ok {
		value = config.ReadEnv(config.Root()).String("LOG_CHANNEL", "")
	}
	if value != "" {
		if normalized := normalizeLogChannels(value); normalized != value {
			_ = os.Setenv("LOG_CHANNEL", normalized)
		}
	}
}

func normalizeLogChannels(value string) string {
	channels := make([]string, 0, 2)
	seen := map[string]bool{}
	add := func(name string) {
		if name != "" && !seen[name] {
			seen[name] = true
			channels = append(channels, name)
		}
	}

	for _, part := range strings.Split(value, ",") {
		switch strings.ToLower(strings.TrimSpace(part)) {
		case "stderr", "stdout", "daily", "laravel-cloud-socket":
			add(strings.ToLower(strings.TrimSpace(part)))
		case "stack", "single", "syslog", "errorlog", "null", "emergency":
			add("stderr")
		}
	}
	if len(channels) == 0 {
		return "stderr"
	}

	return strings.Join(channels, ",")
}

func configure(cfg *config.Config, env *config.Env) {
	configureDatabase(cfg, env)
	configureRedis(cfg, env)
	configureBroadcasting(cfg, env)
	configureFilesystems(cfg, env)
}

func configureFilesystems(cfg *config.Config, env *config.Env) {
	if env.String("AWS_BUCKET", "") != "" {
		cfg.Filesystems.Disks["public"] = config.S3Disk{
			Bucket:      env.String("AWS_BUCKET", ""),
			Region:      env.String("AWS_DEFAULT_REGION", "auto"),
			Endpoint:    env.String("AWS_ENDPOINT", ""),
			PathStyle:   env.Bool("AWS_USE_PATH_STYLE_ENDPOINT", false),
			URL:         env.String("AWS_URL", ""),
			Credentials: awsCredentials(env, "AWS_"),
		}
	} else {
		cfg.Filesystems.Disks["public"] = config.LocalDisk{
			Root:   "storage/app/public",
			Mount:  "/storage",
			Public: true,
		}
	}

	privateBucket := env.String("AWS_PRIVATE_BUCKET", "")
	if privateBucket != "" {
		cfg.Filesystems.Disks["private"] = config.S3Disk{
			Bucket:      privateBucket,
			Region:      firstNonEmpty(env.String("AWS_PRIVATE_DEFAULT_REGION", ""), env.String("AWS_DEFAULT_REGION", ""), "auto"),
			Endpoint:    firstNonEmpty(env.String("AWS_PRIVATE_ENDPOINT", ""), env.String("AWS_ENDPOINT", "")),
			PathStyle:   env.Bool("AWS_PRIVATE_USE_PATH_STYLE_ENDPOINT", env.Bool("AWS_USE_PATH_STYLE_ENDPOINT", false)),
			URL:         env.String("AWS_PRIVATE_URL", ""),
			Credentials: awsCredentials(env, "AWS_PRIVATE_"),
		}
	} else {
		cfg.Filesystems.Disks["private"] = config.LocalDisk{
			Root:  "storage/app/private",
			Mount: "/storage/private",
		}
	}
}

func awsCredentials(env *config.Env, prefix string) config.AWSCredentials {
	return config.AWSCredentials{
		AccessKeyID:     firstNonEmpty(env.String(prefix+"ACCESS_KEY_ID", ""), env.String("AWS_ACCESS_KEY_ID", "")),
		SecretAccessKey: firstNonEmpty(env.String(prefix+"SECRET_ACCESS_KEY", ""), env.String("AWS_SECRET_ACCESS_KEY", "")),
		SessionToken:    env.String("AWS_SESSION_TOKEN", ""),
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}

	return ""
}

// configureDatabase accepts the DB_CONNECTION / DB_HOST / DB_PORT / ...
// variables used by the original PHP application when DATABASE_URL is absent.
func configureDatabase(cfg *config.Config, env *config.Env) {
	if env.String("DATABASE_URL", "") == "" {
		if legacyURL := legacyDatabaseURL(env); legacyURL != "" {
			cfg.Database.URL = legacyURL
			if env.String("QUEUE_CONNECTION", "") == "" {
				cfg.Queue.Default = "database"
			}
		}
	}

	if cfg.Database.Default != "" {
		if _, ok := cfg.Database.Connections[cfg.Database.Default]; !ok {
			cfg.Database.Default = ""
		}
	}
}

func legacyDatabaseURL(env *config.Env) string {
	if dbURL := env.String("DB_URL", ""); dbURL != "" {
		return dbURL
	}

	connection := strings.ToLower(env.String("DB_CONNECTION", "sqlite"))
	switch connection {
	case "sqlite", "sqlite3":
		path := env.String("DB_DATABASE", "database/database.sqlite")
		if path == ":memory:" || path == "::memory:" {
			return "sqlite::memory:"
		}
		path = filepath.ToSlash(path)
		if filepath.IsAbs(path) {
			return "sqlite://" + path
		}
		return "sqlite:" + path
	case "pgsql", "postgres", "postgresql":
		return buildLegacyDatabaseURL(env, "postgres", "5432", "laravel", "root")
	case "mysql":
		return buildLegacyDatabaseURL(env, "mysql", "3306", "laravel", "root")
	case "mariadb":
		return buildLegacyDatabaseURL(env, "mariadb", "3306", "laravel", "root")
	default:
		return ""
	}
}

func buildLegacyDatabaseURL(env *config.Env, scheme, defaultPort, defaultDatabase, defaultUser string) string {
	host := env.String("DB_HOST", "127.0.0.1")
	port := env.String("DB_PORT", defaultPort)
	database := env.String("DB_DATABASE", defaultDatabase)
	username := env.String("DB_USERNAME", defaultUser)
	password := env.String("DB_PASSWORD", "")

	u := &url.URL{Scheme: scheme, Path: "/" + strings.TrimPrefix(database, "/")}
	query := url.Values{}
	if strings.HasPrefix(host, "/") {
		query.Set("host", host)
		if port != "" {
			query.Set("port", port)
		}
	} else {
		u.Host = net.JoinHostPort(host, port)
	}

	if username != "" {
		if password != "" {
			u.User = url.UserPassword(username, password)
		} else {
			u.User = url.User(username)
		}
	}
	if scheme == "postgres" {
		if sslmode := env.String("DB_SSLMODE", ""); sslmode != "" {
			query.Set("sslmode", sslmode)
		}
	}
	if len(query) > 0 {
		u.RawQuery = query.Encode()
	}

	return u.String()
}

func configureRedis(cfg *config.Config, env *config.Env) {
	if env.String("REDIS_URL", "") != "" {
		return
	}

	host := env.String("REDIS_HOST", "")
	if host == "" {
		return
	}

	port := env.String("REDIS_PORT", "6379")
	u := &url.URL{Scheme: "redis", Host: net.JoinHostPort(host, port)}
	username := env.String("REDIS_USERNAME", "")
	password := env.String("REDIS_PASSWORD", "")
	if username != "" {
		if password != "" {
			u.User = url.UserPassword(username, password)
		} else {
			u.User = url.User(username)
		}
	} else if password != "" {
		u.User = url.UserPassword("", password)
	}
	redisURL := u.String()

	defaultConn := cfg.Redis.Connections["default"]
	defaultConn.URL = redisURL
	defaultConn.DB = env.Int("REDIS_DB", 0)

	cacheConn := cfg.Redis.Connections["cache"]
	cacheConn.URL = redisURL
	cacheConn.DB = env.Int("REDIS_CACHE_DB", 1)

	cfg.Redis.Connections["default"] = defaultConn
	cfg.Redis.Connections["cache"] = cacheConn
}

// configureBroadcasting bridges the original PUSHER_* Reverb/Soketi setup and
// the newer REVERB_* setup, then ensures the in-container Reverb server has an
// application to serve.
func configureBroadcasting(cfg *config.Config, env *config.Env) {
	pusherID := env.String("PUSHER_APP_ID", "")
	pusherKey := env.String("PUSHER_APP_KEY", "")
	pusherSecret := env.String("PUSHER_APP_SECRET", "")

	reverb := cfg.Broadcasting.Connections["reverb"]
	if reverb.AppID == "" {
		reverb.AppID = pusherID
	}
	if reverb.Key == "" {
		reverb.Key = pusherKey
	}
	if reverb.Secret == "" {
		reverb.Secret = pusherSecret
	}
	cfg.Broadcasting.Connections["reverb"] = reverb

	if pusherID != "" || pusherKey != "" || pusherSecret != "" {
		host := env.String("PUSHER_HOST", "")
		port := env.String("PUSHER_PORT", "443")
		scheme := env.String("PUSHER_SCHEME", "https")
		pusherURL := ""
		if host != "" {
			pusherURL = scheme + "://" + net.JoinHostPort(strings.Trim(host, "[]"), port)
		}
		cfg.Broadcasting.Connections["pusher"] = config.BroadcastConnection{
			Driver: "reverb",
			AppID:  pusherID,
			Key:    pusherKey,
			Secret: pusherSecret,
			URL:    pusherURL,
		}
	}

	switch strings.ToLower(cfg.Broadcasting.Connection) {
	case "", "null":
		if reverb.Key != "" {
			cfg.Broadcasting.Connection = "reverb"
		}
	case "pusher":
		if pusher, ok := cfg.Broadcasting.Connections["pusher"]; (!ok || pusher.Key == "") && reverb.Key != "" {
			cfg.Broadcasting.Connection = "reverb"
		}
	}

	if len(cfg.Reverb.Apps) == 0 && reverb.AppID != "" && reverb.Key != "" && reverb.Secret != "" {
		cfg.Reverb.Apps = []config.ReverbApp{config.NewReverbApp(reverb.AppID, reverb.Key, reverb.Secret)}
	}
}
