// Copyright 2018 Percona LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package db

import (
	"os"
	"time"

	"github.com/alecthomas/kingpin"
	"github.com/pkg/errors"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/healthcheck/pkg"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/dds/mongo"
)

var (
	DefaultMongoDBHost            = "localhost"
	DefaultMongoDBPort            = "27017"
	DefaultMongoDBAuthDB          = "admin"
	DefaultMongoDBTimeout         = "5s"
	DefaultMongoDBTimeoutDuration = time.Duration(5) * time.Second
)

type Config struct {
	mongo.Config
	SSL *SSLConfig
}

func getDefaultMongoDBAddress() string {
	hostname := DefaultMongoDBHost

	mongodbPort := os.Getenv(pkg.EnvDDSBPort)
	if mongodbPort != "" {
		return hostname + ":" + mongodbPort
	}
	return hostname + ":" + DefaultMongoDBPort
}

func NewConfig(app *kingpin.Application, envUser string, envPassword string) (*Config, error) {
	conf := &Config{}
	app.Flag(
		"address",
		"sequoiadb-dds address (hostname:port), defaults to '$TASK_NAME.$FRAMEWORK_HOST:$SEQUOIADB_DDS_PORT' if the env vars are available and SSL is used, if not the default is '"+DefaultMongoDBHost+":"+DefaultMongoDBPort+"'",
	).Default(getDefaultMongoDBAddress()).StringsVar(&conf.Hosts)
	app.Flag(
		"replset",
		"sequoiadb-dds replica set name, overridden by env var "+pkg.EnvDDSReplset,
	).Envar(pkg.EnvDDSReplset).StringVar(&conf.ReplSetName)
	app.Flag(
		"username",
		"sequoiadb-dds auth username, this flag or env var "+envUser+" is required",
	).Envar(envUser).Required().StringVar(&conf.Username)

	pwdFile := "/etc/users-secret/SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD"
	if _, err := os.Stat(pwdFile); err == nil {
		pass, err := os.ReadFile(pwdFile)
		if err != nil {
			return nil, errors.Wrapf(err, "read %s", pwdFile)
		}

		conf.Password = string(pass)
	} else if os.IsNotExist(err) {
		app.Flag(
			"password",
			"sequoiadb-dds auth password, this flag or env var "+envPassword+" is required",
		).Envar(envPassword).Required().StringVar(&conf.Password)
	} else {
		return nil, errors.Wrap(err, "failed to get password")
	}

	ssl := &SSLConfig{}
	app.Flag(
		"ssl",
		"enable SSL secured sequoiadb-dds connection, overridden by env var "+pkg.EnvDDSNetSSLEnabled,
	).Envar(pkg.EnvDDSNetSSLEnabled).BoolVar(&ssl.Enabled)
	app.Flag(
		"sslPEMKeyFile",
		"path to client SSL Certificate file (including key, in PEM format), overridden by env var "+pkg.EnvDDSNetSSLPEMKeyFile,
	).Envar(pkg.EnvDDSNetSSLPEMKeyFile).StringVar(&ssl.PEMKeyFile)
	app.Flag(
		"sslCAFile",
		"path to SSL Certificate Authority file (in PEM format), overridden by env var "+pkg.EnvDDSNetSSLCAFile,
	).Envar(pkg.EnvDDSNetSSLCAFile).StringVar(&ssl.CAFile)
	app.Flag(
		"sslInsecure",
		"skip validation of the SSL certificate and hostname, overridden by env var "+pkg.EnvDDSNetSSLInsecure,
	).Envar(pkg.EnvDDSNetSSLInsecure).BoolVar(&ssl.Insecure)

	conf.SSL = ssl

	return conf, nil
}
