package bootstrap

import "go.laravel.com/config"

// Два диски над одним приватним бакетом, як `media` і `s3_public` у PHP-версії:
// `media` — для запису й читання за внутрішньою адресою сховища (у Docker це `minio:9000`),
// `media_public` — лише для підпису тимчасових посилань за адресою, яку бачить браузер.
// Хост входить у підпис S3, тому підписувати внутрішньою адресою не можна.
func configureDisks(cfg *config.Config, env *config.Env) {
	// Локальні значення за замовчуванням — лише для local і testing; деінде без змінних
	// застосунок не стартує, а не тихо бере ключі з репозиторію.
	value := func(name, local string) string {
		if cfg.App.Env == config.Local || cfg.App.Env == config.Testing {
			return env.String(name, local)
		}
		return env.Require(name)
	}

	credentials := config.AWSCredentials{
		AccessKeyID:     value("MEDIA_ACCESS_KEY_ID", "klitynka"),
		SecretAccessKey: value("MEDIA_SECRET_ACCESS_KEY", "klitynka-secret"),
	}
	disk := func(endpoint string) config.S3Disk {
		return config.S3Disk{
			Bucket:      env.String("MEDIA_BUCKET", "klitynka"),
			Region:      env.String("MEDIA_REGION", "us-east-1"),
			Endpoint:    endpoint,
			PathStyle:   true,
			Credentials: credentials,
		}
	}

	cfg.Filesystems.Disks["media"] = disk(value("MEDIA_ENDPOINT", "http://localhost:9020"))
	// Локально — 127.0.0.1, а не localhost: кукі не розрізняють порти, і браузер шле кукі
	// застосунку з localhost:8010 у MinIO, який відповідає 400 MetadataTooLarge.
	cfg.Filesystems.Disks["media_public"] = disk(value("MEDIA_PUBLIC_ENDPOINT", "http://127.0.0.1:9020"))
}
