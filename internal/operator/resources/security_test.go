// Copyright SAP SE
// SPDX-License-Identifier: Apache-2.0

package resources

import (
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
)

// Any other uid breaks pod startup with permission errors.
func TestHardenedUIDsMatchBaseImages(t *testing.T) {
	if ubuntuNobody != 65534 {
		t.Errorf("ubuntuNobody:\ngot:  %d\nwant: 65534 (Ubuntu nobody)", ubuntuNobody)
	}
	if distrolessNobody != 65532 {
		t.Errorf("distrolessNobody:\ngot:  %d\nwant: 65532 (distroless nobody)", distrolessNobody)
	}
}

// checkHardenedContainerSecurityContext asserts Kubernetes restricted profile
func checkHardenedContainerSecurityContext(t *testing.T, container string, sc *corev1.SecurityContext, uid int64) {
	t.Helper()
	if sc == nil {
		t.Errorf("container %q is missing a securityContext", container)
		return
	}
	if sc.RunAsUser == nil || *sc.RunAsUser != uid {
		t.Errorf("container %q runAsUser:\ngot:  %v\nwant: %d", container, sc.RunAsUser, uid)
	}
	if sc.RunAsGroup == nil || *sc.RunAsGroup != uid {
		t.Errorf("container %q runAsGroup:\ngot:  %v\nwant: %d", container, sc.RunAsGroup, uid)
	}
	if sc.RunAsNonRoot == nil || !*sc.RunAsNonRoot {
		t.Errorf("container %q must set runAsNonRoot:\ngot:  %+v", container, sc)
	}
	if sc.Privileged == nil || *sc.Privileged {
		t.Errorf("container %q must not be privileged:\ngot:  %+v", container, sc)
	}
	if sc.AllowPrivilegeEscalation == nil || *sc.AllowPrivilegeEscalation {
		t.Errorf("container %q must not allow privilege escalation:\ngot:  %+v", container, sc)
	}
	if sc.ReadOnlyRootFilesystem == nil || !*sc.ReadOnlyRootFilesystem {
		t.Errorf("container %q must set a read-only root filesystem:\ngot:  %+v", container, sc)
	}
	if sc.Capabilities == nil || !slices.Contains(sc.Capabilities.Drop, "ALL") {
		t.Errorf("container %q must drop all capabilities:\ngot:  %+v", container, sc.Capabilities)
	}
	if sc.SeccompProfile == nil || sc.SeccompProfile.Type != corev1.SeccompProfileTypeRuntimeDefault {
		t.Errorf("container %q seccompProfile:\ngot:  %+v\nwant: runtime default", container, sc.SeccompProfile)
	}
}

// checkHardenedPodSecurityContext asserts Kubernetes restricted profile
func checkHardenedPodSecurityContext(t *testing.T, psc *corev1.PodSecurityContext, uid int64, fsGroup *int64) {
	t.Helper()
	if psc == nil {
		t.Error("pod is missing a securityContext")
		return
	}
	if psc.RunAsUser == nil || *psc.RunAsUser != uid {
		t.Errorf("pod runAsUser:\ngot:  %v\nwant: %d", psc.RunAsUser, uid)
	}
	if psc.RunAsGroup == nil || *psc.RunAsGroup != uid {
		t.Errorf("pod runAsGroup:\ngot:  %v\nwant: %d", psc.RunAsGroup, uid)
	}
	if psc.RunAsNonRoot == nil || !*psc.RunAsNonRoot {
		t.Errorf("pod must set runAsNonRoot:\ngot:  %+v", psc)
	}
	switch {
	case fsGroup == nil && psc.FSGroup != nil:
		t.Errorf("pod fsGroup:\ngot:  %d\nwant: unset", *psc.FSGroup)
	case fsGroup != nil && (psc.FSGroup == nil || *psc.FSGroup != *fsGroup):
		t.Errorf("pod fsGroup:\ngot:  %v\nwant: %d", psc.FSGroup, *fsGroup)
	}
	if psc.SeccompProfile == nil || psc.SeccompProfile.Type != corev1.SeccompProfileTypeRuntimeDefault {
		t.Errorf("pod seccompProfile:\ngot:  %+v\nwant: runtime default", psc.SeccompProfile)
	}
}
