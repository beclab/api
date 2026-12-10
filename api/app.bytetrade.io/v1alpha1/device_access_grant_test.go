package v1alpha1

import (
	"testing"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestDeviceAccessGrantDeepCopy(t *testing.T) {
	original := &DeviceAccessGrant{
		Spec: DeviceAccessGrantSpec{
			Adapters: []DeviceAccessAdapterGrant{{
				Permissions: []DeviceAccessPermission{DeviceAccessPermissionAudioCapture},
			}},
			Capabilities: []DeviceAccessCapability{{
				Profiles: []string{"headset-head-unit"},
			}},
		},
		Status: DeviceAccessGrantStatus{
			Conditions: []metav1.Condition{{Type: "Ready"}},
		},
	}

	copy := original.DeepCopy()
	copy.Spec.Adapters[0].Permissions[0] = DeviceAccessPermissionAudioPlayback
	copy.Spec.Capabilities[0].Profiles[0] = "a2dp-sink"
	copy.Status.Conditions[0].Type = "Synced"

	if got := original.Spec.Adapters[0].Permissions[0]; got != DeviceAccessPermissionAudioCapture {
		t.Fatalf("permissions share backing storage: %q", got)
	}
	if got := original.Spec.Capabilities[0].Profiles[0]; got != "headset-head-unit" {
		t.Fatalf("profiles share backing storage: %q", got)
	}
	if got := original.Status.Conditions[0].Type; got != "Ready" {
		t.Fatalf("conditions share backing storage: %q", got)
	}
}
