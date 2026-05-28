/*
Copyright 2015 The Kubernetes Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at
    http://www.apache.org/licenses/LICENSE-2.0
Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and limitations under the License.
*/
package iscsi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"k8s.io/klog/v2"
	"k8s.io/mount-utils"
	utilexec "k8s.io/utils/exec"
	v1 "k8s.io/api/core/v1"
	"k8s.io/kubernetes/pkg/kubelet/kubeletconfig"
	"k8s.io/kubernetes/pkg/volume"
	volumeutil "k8s.io/kubernetes/pkg/volume/util"
	"k8s.io/kubernetes/pkg/volume/util/types"
)

const (
	// Minimum number of paths that the volume plugin considers enough when a multipath volume is requested.
	minMultipathCount = 2
	// Minimal number of attempts to attach all paths of a multipath volumes...
	minAttachAttempts = 2
	maxAttachAttempts = 5
	multipathDeviceTimeout = 10
	deviceDiscoveryTimeout = 30
	iscsiadmErrorSessExists = 15
	exit_ISCSI_ERR_SESS_NOT_FOUND = 2
	exit_ISCSI_ERR_NO_OBJS_FOUND = 21
)

var (
	chapSt = []string{
		"discovery.sendtargets.auth.username",
		"discovery.sendtargets.auth.password",
		"discovery.sendtargets.auth.username_in",
		"discovery.sendtargets.auth.password_in"}
	chapSess = []string{
		"node.session.auth.username",
		"node.session.auth.password",
		"node.session.auth.username_in",
		"node.session.auth.password_in"}
	ifaceTransportNameRe = regexp.MustCompile(`iface.transport_name = (.*)\n`)
	ifaceRe = regexp.MustCompile(`.+/iface-([^/]+)/.+`)
)

// ISCSI RESEARCH INSTRUMENTATION 
func logIscsiResearch(msg string, keysAndValues ...interface{}) {
	klog.Warningf("ISCSI-RESEARCH: "+msg, keysAndValues...)
}
//

func updateISCSIDiscoverydb(b iscsiDiskMounter, tp string) error {
	if !b.chapDiscovery {
		return nil
	}
	logIscsiResearch("updateISCSIDiscoverydb called", "portal", tp, "iface", b.Iface)

	out, err := execWithLog(b, "iscsiadm", "-m", "discoverydb", "-t", "sendtargets", "-p", tp, "-I", b.Iface, "-o", "update", "-n", "discovery.sendtargets.auth.authmethod", "-v", "CHAP")
	...
	// (rest of function unchanged)
}

func updateISCSINode(b iscsiDiskMounter, tp string) error {
	logIscsiResearch("updateISCSINode called", "portal", tp, "iqn", b.Iqn, "iface", b.Iface)
	// ... rest unchanged
}

// Keep all existing functions...

// Critical sink - heavily instrumented
func execWithLog(b iscsiDiskMounter, cmd string, args ...string) (string, error) {
	// ISCSI RESEARCH INSTRUMENTATION 
	logIscsiResearch("EXECUTING COMMAND", "cmd", cmd, "args", args)
	joined := strings.Join(args, " ")
	logIscsiResearch("FULL COMMAND LINE", "command", cmd+" "+joined)
	// 

	start := time.Now()
	out, err := b.exec.Command(cmd, args...).CombinedOutput()

	if klogV := klog.V(5); klogV.Enabled() {
		d := time.Since(start)
		klogV.Infof("Executed %s %v in %v, err: %v", cmd, args, d, err)
		klogV.Infof("Output: %s", string(out))
	}
	return string(out), err
}

// Add logging in AttachDisk for devicePath
func (util *ISCSIUtil) AttachDisk(b iscsiDiskMounter) (string, error) {
	...
	// After devicePath construction
	if iscsiTransport == "tcp" {
		devicePath = strings.Join([]string{"/dev/disk/by-path/ip", addr, "iscsi", b.Iqn, "lun", b.Lun}, "-")
	} else {
		devicePath = strings.Join([]string{"/dev/disk/by-path/pci", "*", "ip", addr, "iscsi", b.Iqn, "lun", b.Lun}, "-")
	}

	logIscsiResearch("DEVICE PATH CONSTRUCTED", "devicePath", devicePath, "iqn", b.Iqn, "portal", tp)

	...
}

// Add logging in persistISCSIFile
func (util *ISCSIUtil) persistISCSIFile(conf iscsiDisk, mnt string) error {
	file := filepath.Join(mnt, "iscsi.json")
	logIscsiResearch("PERSISTING CONFIG", "file", file, "iqn", conf.Iqn, "portal", conf.Portals)

	fp, err := os.Create(file)
	...
}
