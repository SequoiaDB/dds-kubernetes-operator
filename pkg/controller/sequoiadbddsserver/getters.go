package sequoiadbddsserver

import (
	"context"

	"github.com/pkg/errors"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/selection"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	api "github.com/sequoiadb/sequoiadb-dds-kubernetes-operator/pkg/apis/dds/v1"
)

func (r *ReconcileSequoiaDBDDSServer) getMongodPods(ctx context.Context, cr *api.SequoiaDBDDSServer) (corev1.PodList, error) {
	mongodPods := corev1.PodList{}
	err := r.client.List(ctx,
		&mongodPods,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.MongodLabels(cr)),
		},
	)

	return mongodPods, err
}

func (r *ReconcileSequoiaDBDDSServer) getMongosDeployment(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.Deployment, error) {
	mongos := appsv1.Deployment{}

	err := r.client.Get(ctx, cr.MongosNamespacedName(), &mongos)

	return mongos, err

}

func (r *ReconcileSequoiaDBDDSServer) getMongosPods(ctx context.Context, cr *api.SequoiaDBDDSServer) (corev1.PodList, error) {
	mongosPods := corev1.PodList{}
	err := r.client.List(ctx,
		&mongosPods,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.MongosLabels(cr)),
		},
	)

	return mongosPods, err
}

func (r *ReconcileSequoiaDBDDSServer) getArbiterStatefulset(ctx context.Context, cr *api.SequoiaDBDDSServer, rs string) (appsv1.StatefulSet, error) {
	list := appsv1.StatefulSetList{}

	l := api.ArbiterLabels(cr)
	l["app.kubernetes.io/replset"] = rs

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(l),
		},
	)

	if len(list.Items) != 1 {
		return appsv1.StatefulSet{}, errors.Errorf("invalid sfs arbiter count: %d", len(list.Items))
	}

	return list.Items[0], err
}

func (r *ReconcileSequoiaDBDDSServer) getRsStatefulset(ctx context.Context, cr *api.SequoiaDBDDSServer, rs string) (appsv1.StatefulSet, error) {
	sts := appsv1.StatefulSet{}

	err := r.client.Get(ctx, cr.StatefulsetNamespacedName(rs), &sts)

	return sts, err
}

func (r *ReconcileSequoiaDBDDSServer) getArbiterStatefulsets(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.StatefulSetList, error) {
	list := appsv1.StatefulSetList{}

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.ArbiterLabels(cr)),
		},
	)

	return list, err
}

func (r *ReconcileSequoiaDBDDSServer) getMongodStatefulsets(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.StatefulSetList, error) {
	list := appsv1.StatefulSetList{}

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.MongodLabels(cr)),
		},
	)

	return list, err
}

func (r *ReconcileSequoiaDBDDSServer) getStatefulsetsExceptMongos(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.StatefulSetList, error) {
	list := appsv1.StatefulSetList{}

	selectors := labels.SelectorFromSet(api.ClusterLabels(cr))

	req, err := labels.NewRequirement("app.kubernetes.io/component", selection.NotEquals, []string{"mongos"})
	if err != nil {
		return list, errors.Wrap(err, "get selector requirement")
	}
	selectors = selectors.Add(*req)

	err = r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: selectors,
		},
	)

	return list, err
}

func (r *ReconcileSequoiaDBDDSServer) getAllstatefulsets(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.StatefulSetList, error) {
	list := appsv1.StatefulSetList{}
	filteredList := appsv1.StatefulSetList{}

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.ClusterLabels(cr)),
		},
	)

	for _, sts := range list.Items {
		if metav1.IsControlledBy(&sts, cr) {
			filteredList.Items = append(filteredList.Items, sts)
		}
	}

	return filteredList, err
}

func (r *ReconcileSequoiaDBDDSServer) getCfgStatefulset(ctx context.Context, cr *api.SequoiaDBDDSServer) (appsv1.StatefulSet, error) {
	sts := appsv1.StatefulSet{}
	err := r.client.Get(ctx, types.NamespacedName{Name: cr.Name + "-" + api.ConfigReplSetName, Namespace: cr.Namespace}, &sts)
	return sts, err
}

func (r *ReconcileSequoiaDBDDSServer) getAllPVCs(ctx context.Context, cr *api.SequoiaDBDDSServer) (corev1.PersistentVolumeClaimList, error) {
	list := corev1.PersistentVolumeClaimList{}

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.ClusterLabels(cr)),
		},
	)

	return list, err
}

func (r *ReconcileSequoiaDBDDSServer) getMongodPVCs(ctx context.Context, cr *api.SequoiaDBDDSServer) (corev1.PersistentVolumeClaimList, error) {
	list := corev1.PersistentVolumeClaimList{}

	err := r.client.List(ctx,
		&list,
		&client.ListOptions{
			Namespace:     cr.Namespace,
			LabelSelector: labels.SelectorFromSet(api.MongodLabels(cr)),
		},
	)

	return list, err
}
