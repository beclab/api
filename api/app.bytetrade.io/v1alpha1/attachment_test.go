package v1alpha1

import "testing"

func TestApplicationDeepCopyCopiesAttachments(t *testing.T) {
	app := &Application{Spec: ApplicationSpec{Attachments: []Attachment{{
		Workload:    "frigate",
		Type:        "device.bluetooth",
		Ref:         "devices.bytetrade.io/bluetooth-p-adapter",
		Permissions: []string{AttachmentPermissionAudioCapture, AttachmentPermissionGamepadInput},
	}}}}

	copy := app.DeepCopy()
	copy.Spec.Attachments[0].Ref = "devices.bytetrade.io/bluetooth-p-other"
	copy.Spec.Attachments[0].Permissions[0] = AttachmentPermissionAudioPlayback
	if app.Spec.Attachments[0].Ref != "devices.bytetrade.io/bluetooth-p-adapter" {
		t.Fatalf("DeepCopy shared attachment storage with the original")
	}
	if app.Spec.Attachments[0].Permissions[0] != AttachmentPermissionAudioCapture {
		t.Fatalf("DeepCopy shared attachment permissions with the original")
	}
}

func TestBluetoothSessionDeepCopyCopiesCapabilities(t *testing.T) {
	session := &BluetoothSession{Status: BluetoothSessionStatus{Capabilities: []BluetoothCapabilityStatus{{
		Type:  "device.audio",
		Ref:   "devices.bytetrade.io/audio-bt-test",
		State: BluetoothCapabilityStateReady,
	}}}}

	copy := session.DeepCopy()
	copy.Status.Capabilities[0].State = BluetoothCapabilityStateOffline
	if session.Status.Capabilities[0].State != BluetoothCapabilityStateReady {
		t.Fatalf("DeepCopy shared capability storage with the original")
	}
}
