package sequoiadbddsserver

import (
	"context"

	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/apis/dds/v1"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/dds"
	"github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/dds/mongo"
)

type MongoClientProvider interface {
	Mongo(ctx context.Context, cr *api.SequoiaDBDDSServer, rs api.ReplsetSpec, role api.UserRole) (mongo.Client, error)
	Mongos(ctx context.Context, cr *api.SequoiaDBDDSServer, role api.UserRole) (mongo.Client, error)
	Standalone(ctx context.Context, cr *api.SequoiaDBDDSServer, role api.UserRole, host string) (mongo.Client, error)
}

func (r *ReconcileSequoiaDBDDSServer) MongoClientProvider() MongoClientProvider {
	if r.mongoClientProvider == nil {
		return &mongoClientProvider{r.client}
	}
	return r.mongoClientProvider
}

type mongoClientProvider struct {
	k8sclient client.Client
}

func (p *mongoClientProvider) Mongo(ctx context.Context, cr *api.SequoiaDBDDSServer, rs api.ReplsetSpec, role api.UserRole) (mongo.Client, error) {
	c, err := getInternalCredentials(ctx, p.k8sclient, cr, role)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get credentials")
	}

	return dds.MongoClient(ctx, p.k8sclient, cr, rs, c)
}

func (p *mongoClientProvider) Mongos(ctx context.Context, cr *api.SequoiaDBDDSServer, role api.UserRole) (mongo.Client, error) {
	c, err := getInternalCredentials(ctx, p.k8sclient, cr, role)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get credentials")
	}

	return dds.MongosClient(ctx, p.k8sclient, cr, c)
}

func (p *mongoClientProvider) Standalone(ctx context.Context, cr *api.SequoiaDBDDSServer, role api.UserRole, host string) (mongo.Client, error) {
	c, err := getInternalCredentials(ctx, p.k8sclient, cr, role)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get credentials")
	}

	return dds.StandaloneClient(ctx, p.k8sclient, cr, c, host)
}

func (r *ReconcileSequoiaDBDDSServer) mongoClientWithRole(ctx context.Context, cr *api.SequoiaDBDDSServer, rs api.ReplsetSpec, role api.UserRole) (mongo.Client, error) {
	return r.MongoClientProvider().Mongo(ctx, cr, rs, role)
}

func (r *ReconcileSequoiaDBDDSServer) mongosClientWithRole(ctx context.Context, cr *api.SequoiaDBDDSServer, role api.UserRole) (mongo.Client, error) {
	return r.MongoClientProvider().Mongos(ctx, cr, role)
}

func (r *ReconcileSequoiaDBDDSServer) standaloneClientWithRole(ctx context.Context, cr *api.SequoiaDBDDSServer, rs *api.ReplsetSpec, role api.UserRole, pod corev1.Pod) (mongo.Client, error) {
	host, err := dds.MongoHost(ctx, r.client, cr, cr.Spec.ClusterServiceDNSMode, rs.Name, rs.Expose.Enabled, pod)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get sequoiadb-dds host")
	}
	return r.MongoClientProvider().Standalone(ctx, cr, role, host)
}
