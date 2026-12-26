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
	"reflect"
	"testing"

	"github.com/Netcracker/qubership-mongodb-operator/pkg/utils"
	v12 "k8s.io/api/core/v1"
	v13 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func podWithPvc(node, pvcName string, phase v12.PodPhase, deleting bool) v12.Pod {
	pod := v12.Pod{
		Spec: v12.PodSpec{
			NodeName: node,
			Volumes: []v12.Volume{{
				Name: "data",
				VolumeSource: v12.VolumeSource{
					PersistentVolumeClaim: &v12.PersistentVolumeClaimVolumeSource{ClaimName: pvcName},
				},
			}},
		},
		Status: v12.PodStatus{Phase: phase},
	}
	if deleting {
		now := v13.Now()
		pod.DeletionTimestamp = &now
	}
	return pod
}

func TestPvcHolderNode(t *testing.T) {
	const pvc = "pvc-mongo-ci-data-1"
	tests := []struct {
		name     string
		pods     []v12.Pod
		wantNode string
		wantOk   bool
	}{
		{"clean install, no pods", nil, "", false},
		{"other PVC only", []v12.Pod{podWithPvc("worker9", "pvc-mongo-ci-data-0", v12.PodRunning, false)}, "", false},
		{"data pods on one node", []v12.Pod{
			podWithPvc("worker9", pvc, v12.PodRunning, false),
			podWithPvc("worker9", pvc, v12.PodRunning, false),
			podWithPvc("worker2", "pvc-mongo-ci-data-2", v12.PodRunning, false),
		}, "worker9", true},
		{"pending pod without node is ignored", []v12.Pod{
			podWithPvc("", pvc, v12.PodPending, false),
			podWithPvc("worker9", pvc, v12.PodRunning, false),
		}, "worker9", true},
		{"terminating and finished pods are ignored", []v12.Pod{
			podWithPvc("worker8", pvc, v12.PodRunning, true),
			podWithPvc("worker7", pvc, v12.PodFailed, false),
			podWithPvc("worker6", pvc, v12.PodSucceeded, false),
		}, "", false},
		{"pods on different nodes are not pinned", []v12.Pod{
			podWithPvc("worker9", pvc, v12.PodRunning, false),
			podWithPvc("worker8", pvc, v12.PodRunning, false),
		}, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node, ok := pvcHolderNode(tt.pods, pvc)
			if node != tt.wantNode || ok != tt.wantOk {
				t.Fatalf("pvcHolderNode() = (%q, %v), want (%q, %v)", node, ok, tt.wantNode, tt.wantOk)
			}
		})
	}
}

func hostRequirement(node string) v12.NodeSelectorRequirement {
	return v12.NodeSelectorRequirement{Key: utils.KubeHostName, Operator: v12.NodeSelectorOpIn, Values: []string{node}}
}

func TestWithRequiredNodeKeepsPodAntiAffinity(t *testing.T) {
	antiAffinity := &v12.PodAntiAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: []v12.PodAffinityTerm{{TopologyKey: utils.KubeHostName}},
	}
	in := v12.Affinity{PodAntiAffinity: antiAffinity}

	out := withRequiredNode(in, "worker9")

	if !reflect.DeepEqual(out.PodAntiAffinity, antiAffinity) {
		t.Fatalf("pod anti-affinity changed: %+v", out.PodAntiAffinity)
	}
	want := []v12.NodeSelectorTerm{{MatchExpressions: []v12.NodeSelectorRequirement{hostRequirement("worker9")}}}
	if got := out.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms; !reflect.DeepEqual(got, want) {
		t.Fatalf("node selector terms = %+v, want %+v", got, want)
	}
	if in.NodeAffinity != nil {
		t.Fatal("input affinity was modified")
	}
}

func TestWithRequiredNodeAddsToEveryTerm(t *testing.T) {
	zone := v12.NodeSelectorRequirement{Key: "topology.kubernetes.io/zone", Operator: v12.NodeSelectorOpIn, Values: []string{"a"}}
	pool := v12.NodeSelectorRequirement{Key: "pool", Operator: v12.NodeSelectorOpIn, Values: []string{"db"}}
	in := v12.Affinity{NodeAffinity: &v12.NodeAffinity{
		RequiredDuringSchedulingIgnoredDuringExecution: &v12.NodeSelector{NodeSelectorTerms: []v12.NodeSelectorTerm{
			{MatchExpressions: []v12.NodeSelectorRequirement{zone}},
			{MatchExpressions: []v12.NodeSelectorRequirement{pool}},
		}},
	}}

	out := withRequiredNode(in, "worker9")

	want := []v12.NodeSelectorTerm{
		{MatchExpressions: []v12.NodeSelectorRequirement{zone, hostRequirement("worker9")}},
		{MatchExpressions: []v12.NodeSelectorRequirement{pool, hostRequirement("worker9")}},
	}
	if got := out.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms; !reflect.DeepEqual(got, want) {
		t.Fatalf("node selector terms = %+v, want %+v", got, want)
	}
	if n := len(in.NodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms[0].MatchExpressions); n != 1 {
		t.Fatalf("input affinity was modified: %d expressions in the first term", n)
	}
}
