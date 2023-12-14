package backup

import (
	"strconv"

	corev1 "k8s.io/api/core/v1"

	api "github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/apis/dds/v1"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/dds"
)

// AgentContainer creates the container object for a backup agent
func AgentContainer(cr *api.SequoiaDBDDSServer, replsetName string) corev1.Container {
	fvar := false
	usersSecretName := api.UserSecretName(cr)

	c := corev1.Container{
		Name:            agentContainerName,
		Image:           cr.Spec.Backup.Image,
		ImagePullPolicy: cr.Spec.ImagePullPolicy,
		Env: []corev1.EnvVar{
			{
				Name: "PBM_AGENT_MONGODB_USERNAME",
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						Key: "MONGODB_BACKUP_USER",
						LocalObjectReference: corev1.LocalObjectReference{
							Name: usersSecretName,
						},
						Optional: &fvar,
					},
				},
			},
			{
				Name: "PBM_AGENT_MONGODB_PASSWORD",
				ValueFrom: &corev1.EnvVarSource{
					SecretKeyRef: &corev1.SecretKeySelector{
						Key: "MONGODB_BACKUP_PASSWORD",
						LocalObjectReference: corev1.LocalObjectReference{
							Name: usersSecretName,
						},
						Optional: &fvar,
					},
				},
			},
			{
				Name:  "PBM_MONGODB_REPLSET",
				Value: replsetName,
			},
			{
				Name:  "PBM_MONGODB_PORT",
				Value: strconv.Itoa(int(api.DefaultMongodPort)),
			},
		},
		SecurityContext: cr.Spec.Backup.ContainerSecurityContext,
		Resources:       cr.Spec.Backup.Resources,
	}

	if cr.CompareVersion("1.13.0") >= 0 {
		c.Command = []string{dds.BinMountPath + "/pbm-entry.sh"}
		c.Args = []string{"pbm-agent"}
		if cr.CompareVersion("1.14.0") >= 0 {
			c.Args = []string{"pbm-agent-entrypoint"}
			c.Env = append(c.Env, []corev1.EnvVar{
				{
					Name:  "PBM_AGENT_SIDECAR",
					Value: "true",
				},
				{
					Name:  "PBM_AGENT_SIDECAR_SLEEP",
					Value: "5",
				},
			}...)
		}
		c.VolumeMounts = append(c.VolumeMounts, []corev1.VolumeMount{
			{
				Name:      "ssl",
				MountPath: dds.SSLDir,
				ReadOnly:  true,
			},
			{
				Name:      dds.BinVolumeName,
				MountPath: dds.BinMountPath,
				ReadOnly:  true,
			},
		}...)
	}

	if cr.Spec.Sharding.Enabled {
		c.Env = append(c.Env, corev1.EnvVar{Name: "SHARDED", Value: "TRUE"})
	}

	if cr.CompareVersion("1.14.0") >= 0 {
		c.Env = append(c.Env, []corev1.EnvVar{
			{
				Name: "POD_NAME",
				ValueFrom: &corev1.EnvVarSource{
					FieldRef: &corev1.ObjectFieldSelector{
						FieldPath: "metadata.name",
					},
				},
			},
			{
				Name:  "PBM_MONGODB_URI",
				Value: "mongodb://$(PBM_AGENT_MONGODB_USERNAME):$(PBM_AGENT_MONGODB_PASSWORD)@$(POD_NAME)",
			},
		}...)

		c.VolumeMounts = append(c.VolumeMounts, []corev1.VolumeMount{
			{
				Name:      "mongod-data",
				MountPath: dds.MongodContainerDataDir,
				ReadOnly:  false,
			},
		}...)
	}

	return c
}
