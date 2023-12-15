package apis

import (
	v1 "go.sequoiadb.com/sequoiadb-dds-kubernetes-operator/pkg/apis/dds/v1"
)

func init() {
	// Register the types with the Scheme so the components can map objects to GroupVersionKinds and back
	AddToSchemes = append(AddToSchemes, v1.SchemeBuilder.AddToScheme)
}
