package dds

import (
	"strings"

	corev1 "k8s.io/api/core/v1"

	api "github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/apis/dds/v1"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/version"
)

func EntrypointInitContainer(cr *api.SequoiaDBDDSServer, name, image string, pullPolicy corev1.PullPolicy, command []string) corev1.Container {
	if len(command) == 0 {
		command = []string{"/init-entrypoint.sh"}
	}

	container := corev1.Container{
		VolumeMounts: []corev1.VolumeMount{
			{
				Name:      MongodDataVolClaimName,
				MountPath: "/data/db",
			},
		},
		Image:           image,
		Name:            name,
		Command:         command,
		ImagePullPolicy: pullPolicy,
	}

	if cr.CompareVersion("1.13.0") >= 0 {
		container.VolumeMounts = append(container.VolumeMounts, corev1.VolumeMount{
			Name:      BinVolumeName,
			MountPath: BinMountPath,
		})
	}

	return container
}

func InitContainers(cr *api.SequoiaDBDDSServer, initImage string) []corev1.Container {
	image := cr.Spec.InitImage
	if len(image) == 0 {
		if cr.CompareVersion(version.Version) != 0 {
			image = strings.Split(initImage, ":")[0] + ":" + cr.Spec.CRVersion
		} else {
			image = initImage
		}
	}

	init := EntrypointInitContainer(cr, "dds-init", image, cr.Spec.ImagePullPolicy, nil)

	if cr.CompareVersion("1.14.0") >= 0 {
		init.SecurityContext = cr.Spec.InitContainerSecurityContext
	}

	return []corev1.Container{init}
}
