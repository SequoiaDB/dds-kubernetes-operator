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

package pkg

const (
	// general
	EnvServiceName = "SERVICE_NAME"
	EnvDDSBPort    = "SEQUOIADB_DDS_PORT"
	EnvDDSIp       = "SEQUOIADB_DDS_IP"
	EnvDDSReplset  = "SEQUOIADB_DDS_REPLSET"

	// backup user, not support backup
	// EnvMongoDBBackupUser     = "SEQUOIADB_DDS_BACKUP_USER"
	// EnvMongoDBBackupPassword = "SEQUOIADB_DDS_BACKUP_PASSWORD"

	// clusterAdmin user
	EnvDDSClusterAdminUser     = "SEQUOIADB_DDS_CLUSTER_ADMIN_USER"
	EnvDDSClusterAdminPassword = "SEQUOIADB_DDS_CLUSTER_ADMIN_PASSWORD"

	// clusterMonitor user
	EnvMongoDBClusterMonitorUser     = "SEQUOIADB_DDS_CLUSTER_MONITOR_USER"
	EnvMongoDBClusterMonitorPassword = "SEQUOIADB_DDS_CLUSTER_MONITOR_PASSWORD"

	// userAdmin user
	EnvDDSUserAdminUser     = "SEQUOIADB_DDS_USER_ADMIN_USER"
	EnvDDSUserAdminPassword = "SEQUOIADB_DDS_USER_ADMIN_PASSWORD"

	// mongodb ssl
	EnvDDSNetSSLEnabled    = "SEQUOIADB_DDS_NET_SSL_ENABLED"
	EnvDDSNetSSLInsecure   = "SEQUOIADB_DDS_NET_SSL_INSECURE"
	EnvDDSNetSSLPEMKeyFile = "SEQUOIADB_DDS_NET_SSL_PEM_KEY_FILE"
	EnvDDSNetSSLCAFile     = "SEQUOIADB_DDS_NET_SSL_CA_FILE"

	// replset init
	EnvInitInitiateDelay       = "INIT_INITIATE_DELAY"
	EnvInitMaxConnectTries     = "INIT_MAX_CONNECT_TRIES"
	EnvInitMaxInitReplsetTries = "INIT_MAX_INIT_REPLSET_TRIES"
	EnvInitRetrySleep          = "INIT_RETRY_SLEEP"
)
