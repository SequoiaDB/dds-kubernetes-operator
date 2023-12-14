package controller

import (
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/controller/sequoiadbddsserver"
)

func init() {
	// AddToManagerFuncs is a list of functions to create controllers and add them to a manager.
	AddToManagerFuncs = append(AddToManagerFuncs, sequoiadbddsserver.Add)
}
