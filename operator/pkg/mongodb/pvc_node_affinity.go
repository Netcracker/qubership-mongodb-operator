// Copyright 2024-2025 NetCracker Technology Corporation
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package mongodb

import (
	"github.com/Netcracker/qubership-mongodb-operator/pkg/utils"
	v12 "k8s.io/api/core/v1"
)

// pvcHolderNode returns the node of the running pods that mount pvcName.
//
// A config server pod shares its ReadWriteOnce PVC with the data pods of the same
// replica index. During an upgrade the operator recreates the config server
// StatefulSet while the old data pods still run and keep the volume attached to
// their node. The new config server pod must be scheduled on that node, otherwise
// it hangs in ContainerCreating with a Multi-Attach error.
//
// The second result is false when no pod mounts the PVC (clean install) or when the
// pods run on more than one node; then the caller must not pin the pod.
func pvcHolderNode(pods []v12.Pod, pvcName string) (string, bool) {
	node := ""
	for _, pod := range pods {
		if pod.DeletionTimestamp != nil || pod.Spec.NodeName == "" {
			continue
		}
		if pod.Status.Phase == v12.PodSucceeded || pod.Status.Phase == v12.PodFailed {
			continue
		}
		if !mountsPvc(pod, pvcName) {
			continue
		}
		if node != "" && node != pod.Spec.NodeName {
			return "", false
		}
		node = pod.Spec.NodeName
	}
	return node, node != ""
}

func mountsPvc(pod v12.Pod, pvcName string) bool {
	for _, volume := range pod.Spec.Volumes {
		if volume.PersistentVolumeClaim != nil && volume.PersistentVolumeClaim.ClaimName == pvcName {
			return true
		}
	}
	return false
}

// withRequiredNode returns a copy of affinity that also requires the given node.
// The node requirement is added to every existing required node selector term,
// because the terms are ORed and each one must keep the restriction. The input is
// not modified: it can point to the affinity from the custom resource spec.
func withRequiredNode(affinity v12.Affinity, node string) v12.Affinity {
	result := *affinity.DeepCopy()
	requirement := v12.NodeSelectorRequirement{
		Key:      utils.KubeHostName,
		Operator: v12.NodeSelectorOpIn,
		Values:   []string{node},
	}
	if result.NodeAffinity == nil {
		result.NodeAffinity = &v12.NodeAffinity{}
	}
	required := result.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution
	if required == nil || len(required.NodeSelectorTerms) == 0 {
		result.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution = &v12.NodeSelector{
			NodeSelectorTerms: []v12.NodeSelectorTerm{
				{MatchExpressions: []v12.NodeSelectorRequirement{requirement}},
			},
		}
		return result
	}
	for i := range required.NodeSelectorTerms {
		required.NodeSelectorTerms[i].MatchExpressions = append(
			required.NodeSelectorTerms[i].MatchExpressions, requirement)
	}
	return result
}
