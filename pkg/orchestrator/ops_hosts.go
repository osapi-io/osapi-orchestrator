// Copyright (c) 2026 John Dewey

// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to
// deal in the Software without restriction, including without limitation the
// rights to use, copy, modify, merge, publish, distribute, sublicense, and/or
// sell copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:

// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.

// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING
// FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER
// DEALINGS IN THE SOFTWARE.

package orchestrator

import (
	osapi "github.com/osapi-io/osapi/pkg/sdk/client"
)

// HostnameGet creates a step that runs Hostname.Get on the target: get the hostname of the host.
func (o *Orchestrator) HostnameGet(
	target string,
) *Step {
	return HostStep(o, "get-hostname", Read, target, struct{}{}, noInput(o.Client().Hostname.Get))
}

// HostnameUpdate creates a step that runs Hostname.Update on the target: set the hostname of the host.
func (o *Orchestrator) HostnameUpdate(
	target string,
	input osapi.HostnameUpdateInput,
) *Step {
	return HostStep(o, "update-hostname", Write, target, input, o.Client().Hostname.Update)
}

// StatusGet creates a step that runs Status.Get on the target: get the status summary of the host.
func (o *Orchestrator) StatusGet(
	target string,
) *Step {
	return HostStep(o, "get-status", Read, target, struct{}{}, noInput(o.Client().Status.Get))
}

// UptimeGet creates a step that runs Uptime.Get on the target: get the uptime of the host.
func (o *Orchestrator) UptimeGet(
	target string,
) *Step {
	return HostStep(o, "get-uptime", Read, target, struct{}{}, noInput(o.Client().Uptime.Get))
}

// DiskGet creates a step that runs Disk.Get on the target: get the disk usage of the host.
func (o *Orchestrator) DiskGet(
	target string,
) *Step {
	return HostStep(o, "get-disk", Read, target, struct{}{}, noInput(o.Client().Disk.Get))
}

// MemoryGet creates a step that runs Memory.Get on the target: get the memory usage of the host.
func (o *Orchestrator) MemoryGet(
	target string,
) *Step {
	return HostStep(o, "get-memory", Read, target, struct{}{}, noInput(o.Client().Memory.Get))
}

// LoadGet creates a step that runs Load.Get on the target: get the load averages of the host.
func (o *Orchestrator) LoadGet(
	target string,
) *Step {
	return HostStep(o, "get-load", Read, target, struct{}{}, noInput(o.Client().Load.Get))
}

// OSGet creates a step that runs OS.Get on the target: get the operating system of the host.
func (o *Orchestrator) OSGet(
	target string,
) *Step {
	return HostStep(o, "get-os", Read, target, struct{}{}, noInput(o.Client().OS.Get))
}

// DNSGet creates a step that runs DNS.Get on the target: get the DNS resolvers of an interface.
func (o *Orchestrator) DNSGet(
	target string,
	interfaceName string,
) *Step {
	return HostStep(o, "get-dns", Read, target, interfaceName, o.Client().DNS.Get)
}

// DNSUpdate creates a step that runs DNS.Update on the target: set the DNS resolvers of an interface.
func (o *Orchestrator) DNSUpdate(
	target string,
	input osapi.DNSUpdateInput,
) *Step {
	return HostStep(o, "update-dns", Write, target, input, o.Client().DNS.Update)
}

// DNSDelete creates a step that runs DNS.Delete on the target: drop the DNS resolvers osapi set on.
func (o *Orchestrator) DNSDelete(
	target string,
	input osapi.DNSDeleteInput,
) *Step {
	return HostStep(o, "delete-dns", Write, target, input, o.Client().DNS.Delete)
}

// ConnectivityPing creates a step that runs Connectivity.Ping on the target: ping an address from the.
func (o *Orchestrator) ConnectivityPing(
	target string,
	input osapi.ConnectivityPingInput,
) *Step {
	return HostStep(o, "ping-connectivity", Write, target, input, o.Client().Connectivity.Ping)
}

// InterfaceList creates a step that runs Interface.List on the target: list the network interfaces of the.
func (o *Orchestrator) InterfaceList(
	target string,
	params osapi.InterfaceListParams,
) *Step {
	return HostStep(
		o,
		"list-interface",
		Read,
		target,
		params,
		paramsInput(o.Client().Interface.List),
	)
}

// InterfaceGet creates a step that runs Interface.Get on the target: get a network interface of the.
func (o *Orchestrator) InterfaceGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-interface", Read, target, name, o.Client().Interface.Get)
}

// InterfaceCreate creates a step that runs Interface.Create on the target: configure a network interface.
func (o *Orchestrator) InterfaceCreate(
	target string,
	input osapi.InterfaceCreateInput,
) *Step {
	return HostStep(o, "create-interface", Write, target, input, o.Client().Interface.Create)
}

// InterfaceUpdate creates a step that runs Interface.Update on the target: change the config osapi has of a.
func (o *Orchestrator) InterfaceUpdate(
	target string,
	input osapi.InterfaceUpdateInput,
) *Step {
	return HostStep(o, "update-interface", Write, target, input, o.Client().Interface.Update)
}

// InterfaceDelete creates a step that runs Interface.Delete on the target: drop the config osapi has of a.
func (o *Orchestrator) InterfaceDelete(
	target string,
	input osapi.InterfaceDeleteInput,
) *Step {
	return HostStep(o, "delete-interface", Write, target, input, o.Client().Interface.Delete)
}

// InterfaceRouteList creates a step that runs InterfaceRoute.List on the target: list the routes of an.
func (o *Orchestrator) InterfaceRouteList(
	target string,
	name string,
	params osapi.InterfaceRouteListParams,
) *Step {
	return HostStep(
		o,
		"list-interface-route",
		Read,
		target,
		name,
		withParams(o.Client().InterfaceRoute.List, params),
	)
}

// InterfaceRouteCreate creates a step that runs InterfaceRoute.Create on the target: add a static route to an.
func (o *Orchestrator) InterfaceRouteCreate(
	target string,
	input osapi.InterfaceRouteCreateInput,
) *Step {
	return HostStep(
		o,
		"create-interface-route",
		Write,
		target,
		input,
		o.Client().InterfaceRoute.Create,
	)
}

// InterfaceRouteUpdate creates a step that runs InterfaceRoute.Update on the target: change the gateway or the.
func (o *Orchestrator) InterfaceRouteUpdate(
	target string,
	input osapi.InterfaceRouteUpdateInput,
) *Step {
	return HostStep(
		o,
		"update-interface-route",
		Write,
		target,
		input,
		o.Client().InterfaceRoute.Update,
	)
}

// InterfaceRouteDelete creates a step that runs InterfaceRoute.Delete on the target: drop a route that osapi.
func (o *Orchestrator) InterfaceRouteDelete(
	target string,
	input osapi.InterfaceRouteDeleteInput,
) *Step {
	return HostStep(
		o,
		"delete-interface-route",
		Write,
		target,
		input,
		o.Client().InterfaceRoute.Delete,
	)
}

// NodeFileGet creates a step that runs NodeFile.Get on the target: show whether a deployed file holds what.
func (o *Orchestrator) NodeFileGet(
	target string,
	path string,
) *Step {
	return HostStep(o, "get-node-file", Read, target, path, o.Client().NodeFile.Get)
}

// NodeFileUpdate creates a step that runs NodeFile.Update on the target: deploy an object of the object store, or content, to a path.
func (o *Orchestrator) NodeFileUpdate(
	target string,
	input osapi.NodeFileUpdateInput,
) *Step {
	return HostStep(o, "update-node-file", Write, target, input, o.Client().NodeFile.Update)
}

// NodeFileDelete creates a step that runs NodeFile.Delete on the target: remove a file that osapi deployed.
func (o *Orchestrator) NodeFileDelete(
	target string,
	input osapi.NodeFileDeleteInput,
) *Step {
	return HostStep(o, "delete-node-file", Write, target, input, o.Client().NodeFile.Delete)
}

// DockerList creates a step that runs Docker.List on the target: list the containers of the host.
func (o *Orchestrator) DockerList(
	target string,
	params osapi.DockerListParams,
) *Step {
	return HostStep(o, "list-docker", Read, target, params, paramsInput(o.Client().Docker.List))
}

// DockerGet creates a step that runs Docker.Get on the target: get one container.
func (o *Orchestrator) DockerGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-docker", Read, target, name, o.Client().Docker.Get)
}

// DockerCreate creates a step that runs Docker.Create on the target: create a container.
func (o *Orchestrator) DockerCreate(
	target string,
	input osapi.DockerCreateInput,
) *Step {
	return HostStep(o, "create-docker", UnsafeWrite, target, input, o.Client().Docker.Create)
}

// DockerStart creates a step that runs Docker.Start on the target: start a container.
func (o *Orchestrator) DockerStart(
	target string,
	name string,
) *Step {
	return HostStep(o, "start-docker", Write, target, name, o.Client().Docker.Start)
}

// DockerStop creates a step that runs Docker.Stop on the target: stop a container.
func (o *Orchestrator) DockerStop(
	target string,
	input osapi.DockerStopInput,
) *Step {
	return HostStep(o, "stop-docker", Write, target, input, o.Client().Docker.Stop)
}

// DockerExec creates a step that runs Docker.Exec on the target: run a command in a container.
func (o *Orchestrator) DockerExec(
	target string,
	input osapi.DockerExecInput,
) *Step {
	return HostStep(o, "exec-docker", UnsafeWrite, target, input, o.Client().Docker.Exec)
}

// DockerDelete creates a step that runs Docker.Delete on the target: remove a container.
func (o *Orchestrator) DockerDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-docker", Write, target, name, o.Client().Docker.Delete)
}

// ImagePull creates a step that runs Image.Pull on the target: pull an image.
func (o *Orchestrator) ImagePull(
	target string,
	input osapi.ImagePullInput,
) *Step {
	return HostStep(o, "pull-image", Write, target, input, o.Client().Image.Pull)
}

// ImageDelete creates a step that runs Image.Delete on the target: remove an image.
func (o *Orchestrator) ImageDelete(
	target string,
	input osapi.ImageDeleteInput,
) *Step {
	return HostStep(o, "delete-image", Write, target, input, o.Client().Image.Delete)
}

// ScheduleList creates a step that runs Schedule.List on the target: list the schedules that osapi deployed.
func (o *Orchestrator) ScheduleList(
	target string,
	params osapi.ScheduleListParams,
) *Step {
	return HostStep(o, "list-schedule", Read, target, params, paramsInput(o.Client().Schedule.List))
}

// ScheduleGet creates a step that runs Schedule.Get on the target: get one schedule that osapi deployed.
func (o *Orchestrator) ScheduleGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-schedule", Read, target, name, o.Client().Schedule.Get)
}

// ScheduleCreate creates a step that runs Schedule.Create on the target: deploy a schedule.
func (o *Orchestrator) ScheduleCreate(
	target string,
	input osapi.ScheduleCreateInput,
) *Step {
	return HostStep(o, "create-schedule", Write, target, input, o.Client().Schedule.Create)
}

// ScheduleUpdate creates a step that runs Schedule.Update on the target: deploy a schedule that osapi deployed again.
func (o *Orchestrator) ScheduleUpdate(
	target string,
	input osapi.ScheduleUpdateInput,
) *Step {
	return HostStep(o, "update-schedule", Write, target, input, o.Client().Schedule.Update)
}

// ScheduleDelete creates a step that runs Schedule.Delete on the target: remove a schedule that osapi deployed.
func (o *Orchestrator) ScheduleDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-schedule", Write, target, name, o.Client().Schedule.Delete)
}

// SysctlList creates a step that runs Sysctl.List on the target: list the kernel's parameters and which.
func (o *Orchestrator) SysctlList(
	target string,
	params osapi.SysctlListParams,
) *Step {
	return HostStep(o, "list-sysctl", Read, target, params, paramsInput(o.Client().Sysctl.List))
}

// SysctlGet creates a step that runs Sysctl.Get on the target: get a kernel parameter's current.
func (o *Orchestrator) SysctlGet(
	target string,
	key string,
) *Step {
	return HostStep(o, "get-sysctl", Read, target, key, o.Client().Sysctl.Get)
}

// SysctlCreate creates a step that runs Sysctl.Create on the target: manage a kernel parameter and apply.
func (o *Orchestrator) SysctlCreate(
	target string,
	input osapi.SysctlCreateInput,
) *Step {
	return HostStep(o, "create-sysctl", Write, target, input, o.Client().Sysctl.Create)
}

// SysctlUpdate creates a step that runs Sysctl.Update on the target: set a kernel parameter, manage it,.
func (o *Orchestrator) SysctlUpdate(
	target string,
	input osapi.SysctlUpdateInput,
) *Step {
	return HostStep(o, "update-sysctl", Write, target, input, o.Client().Sysctl.Update)
}

// SysctlDelete creates a step that runs Sysctl.Delete on the target: stop the management of a kernel.
func (o *Orchestrator) SysctlDelete(
	target string,
	key string,
) *Step {
	return HostStep(o, "delete-sysctl", Write, target, key, o.Client().Sysctl.Delete)
}

// NTPGet creates a step that runs NTP.Get on the target: get the sync status of chrony and its.
func (o *Orchestrator) NTPGet(
	target string,
) *Step {
	return HostStep(o, "get-ntp", Read, target, struct{}{}, noInput(o.Client().NTP.Get))
}

// NTPCreate creates a step that runs NTP.Create on the target: set the NTP servers that chrony uses.
func (o *Orchestrator) NTPCreate(
	target string,
	input osapi.NTPCreateInput,
) *Step {
	return HostStep(o, "create-ntp", Write, target, input, o.Client().NTP.Create)
}

// NTPUpdate creates a step that runs NTP.Update on the target: replace the NTP servers that osapi set.
func (o *Orchestrator) NTPUpdate(
	target string,
	input osapi.NTPUpdateInput,
) *Step {
	return HostStep(o, "update-ntp", Write, target, input, o.Client().NTP.Update)
}

// NTPDelete creates a step that runs NTP.Delete on the target: remove the NTP servers that osapi.
func (o *Orchestrator) NTPDelete(
	target string,
) *Step {
	return HostStep(o, "delete-ntp", Write, target, struct{}{}, noInput(o.Client().NTP.Delete))
}

// TimezoneGet creates a step that runs Timezone.Get on the target: get the timezone of the host.
func (o *Orchestrator) TimezoneGet(
	target string,
) *Step {
	return HostStep(o, "get-timezone", Read, target, struct{}{}, noInput(o.Client().Timezone.Get))
}

// TimezoneUpdate creates a step that runs Timezone.Update on the target: set the timezone of the host.
func (o *Orchestrator) TimezoneUpdate(
	target string,
	input osapi.TimezoneUpdateInput,
) *Step {
	return HostStep(o, "update-timezone", Write, target, input, o.Client().Timezone.Update)
}

// ServiceList creates a step that runs Service.List on the target: list the services of the host.
func (o *Orchestrator) ServiceList(
	target string,
	params osapi.ServiceListParams,
) *Step {
	return HostStep(o, "list-service", Read, target, params, paramsInput(o.Client().Service.List))
}

// ServiceGet creates a step that runs Service.Get on the target: get one service.
func (o *Orchestrator) ServiceGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-service", Read, target, name, o.Client().Service.Get)
}

// ServiceCreate creates a step that runs Service.Create on the target: deploy a service.
func (o *Orchestrator) ServiceCreate(
	target string,
	input osapi.ServiceCreateInput,
) *Step {
	return HostStep(o, "create-service", Write, target, input, o.Client().Service.Create)
}

// ServiceUpdate creates a step that runs Service.Update on the target: deploy a new unit file for a.
func (o *Orchestrator) ServiceUpdate(
	target string,
	input osapi.ServiceUpdateInput,
) *Step {
	return HostStep(o, "update-service", Write, target, input, o.Client().Service.Update)
}

// ServiceDelete creates a step that runs Service.Delete on the target: remove a service that osapi.
func (o *Orchestrator) ServiceDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-service", Write, target, name, o.Client().Service.Delete)
}

// ServiceStart creates a step that runs Service.Start on the target: start a service that osapi.
func (o *Orchestrator) ServiceStart(
	target string,
	name string,
) *Step {
	return HostStep(o, "start-service", Write, target, name, o.Client().Service.Start)
}

// ServiceStop creates a step that runs Service.Stop on the target: stop a service that osapi.
func (o *Orchestrator) ServiceStop(
	target string,
	name string,
) *Step {
	return HostStep(o, "stop-service", Write, target, name, o.Client().Service.Stop)
}

// ServiceRestart creates a step that runs Service.Restart on the target: restart a service that.
func (o *Orchestrator) ServiceRestart(
	target string,
	name string,
) *Step {
	return HostStep(o, "restart-service", UnsafeWrite, target, name, o.Client().Service.Restart)
}

// ServiceEnable creates a step that runs Service.Enable on the target: make a service that osapi.
func (o *Orchestrator) ServiceEnable(
	target string,
	name string,
) *Step {
	return HostStep(o, "enable-service", Write, target, name, o.Client().Service.Enable)
}

// ServiceDisable creates a step that runs Service.Disable on the target: make a service that osapi.
func (o *Orchestrator) ServiceDisable(
	target string,
	name string,
) *Step {
	return HostStep(o, "disable-service", Write, target, name, o.Client().Service.Disable)
}

// PackageList creates a step that runs Package.List on the target: list the packages installed on the.
func (o *Orchestrator) PackageList(
	target string,
	params osapi.PackageListParams,
) *Step {
	return HostStep(o, "list-package", Read, target, params, paramsInput(o.Client().Package.List))
}

// PackageGet creates a step that runs Package.Get on the target: get one installed package.
func (o *Orchestrator) PackageGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-package", Read, target, name, o.Client().Package.Get)
}

// PackageCreate creates a step that runs Package.Create on the target: install a package.
func (o *Orchestrator) PackageCreate(
	target string,
	input osapi.PackageCreateInput,
) *Step {
	return HostStep(o, "create-package", Write, target, input, o.Client().Package.Create)
}

// PackageDelete creates a step that runs Package.Delete on the target: remove a package.
func (o *Orchestrator) PackageDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-package", Write, target, name, o.Client().Package.Delete)
}

// PackageUpdatesList creates a step that runs PackageUpdates.List on the target: list the packages the index has.
func (o *Orchestrator) PackageUpdatesList(
	target string,
	params osapi.PackageUpdatesListParams,
) *Step {
	return HostStep(
		o,
		"list-package-updates",
		Read,
		target,
		params,
		paramsInput(o.Client().PackageUpdates.List),
	)
}

// PackageUpdatesUpdate creates a step that runs PackageUpdates.Update on the target: refresh the package index.
func (o *Orchestrator) PackageUpdatesUpdate(
	target string,
) *Step {
	return HostStep(
		o,
		"update-package-updates",
		Write,
		target,
		struct{}{},
		noInput(o.Client().PackageUpdates.Update),
	)
}

// UserList creates a step that runs User.List on the target: list the users of the host.
func (o *Orchestrator) UserList(
	target string,
	params osapi.UserListParams,
) *Step {
	return HostStep(o, "list-user", Read, target, params, paramsInput(o.Client().User.List))
}

// UserGet creates a step that runs User.Get on the target: get one user.
func (o *Orchestrator) UserGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-user", Read, target, name, o.Client().User.Get)
}

// UserCreate creates a step that runs User.Create on the target: add a user.
func (o *Orchestrator) UserCreate(
	target string,
	input osapi.UserCreateInput,
) *Step {
	return HostStep(o, "create-user", Write, target, input, o.Client().User.Create)
}

// UserUpdate creates a step that runs User.Update on the target: change a user.
func (o *Orchestrator) UserUpdate(
	target string,
	input osapi.UserUpdateInput,
) *Step {
	return HostStep(o, "update-user", Write, target, input, o.Client().User.Update)
}

// UserDelete creates a step that runs User.Delete on the target: remove a user.
func (o *Orchestrator) UserDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-user", Write, target, name, o.Client().User.Delete)
}

// UserPasswordUpdate creates a step that runs UserPassword.Update on the target: set the password of a user.
func (o *Orchestrator) UserPasswordUpdate(
	target string,
	input osapi.UserPasswordUpdateInput,
) *Step {
	return HostStep(o, "update-user-password", Write, target, input, o.Client().UserPassword.Update)
}

// UserSSHKeyList creates a step that runs UserSSHKey.List on the target: list the authorized SSH keys of a.
func (o *Orchestrator) UserSSHKeyList(
	target string,
	name string,
	params osapi.UserSSHKeyListParams,
) *Step {
	return HostStep(
		o,
		"list-user-ssh-key",
		Read,
		target,
		name,
		withParams(o.Client().UserSSHKey.List, params),
	)
}

// UserSSHKeyCreate creates a step that runs UserSSHKey.Create on the target: add an authorized SSH key to a.
func (o *Orchestrator) UserSSHKeyCreate(
	target string,
	input osapi.UserSSHKeyCreateInput,
) *Step {
	return HostStep(o, "create-user-ssh-key", Write, target, input, o.Client().UserSSHKey.Create)
}

// UserSSHKeyDelete creates a step that runs UserSSHKey.Delete on the target: remove an authorized SSH key.
func (o *Orchestrator) UserSSHKeyDelete(
	target string,
	input osapi.UserSSHKeyDeleteInput,
) *Step {
	return HostStep(o, "delete-user-ssh-key", Write, target, input, o.Client().UserSSHKey.Delete)
}

// GroupList creates a step that runs Group.List on the target: list the groups of the host.
func (o *Orchestrator) GroupList(
	target string,
	params osapi.GroupListParams,
) *Step {
	return HostStep(o, "list-group", Read, target, params, paramsInput(o.Client().Group.List))
}

// GroupGet creates a step that runs Group.Get on the target: get one group.
func (o *Orchestrator) GroupGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-group", Read, target, name, o.Client().Group.Get)
}

// GroupCreate creates a step that runs Group.Create on the target: add a group.
func (o *Orchestrator) GroupCreate(
	target string,
	input osapi.GroupCreateInput,
) *Step {
	return HostStep(o, "create-group", Write, target, input, o.Client().Group.Create)
}

// GroupUpdate creates a step that runs Group.Update on the target: set the members of a group.
func (o *Orchestrator) GroupUpdate(
	target string,
	input osapi.GroupUpdateInput,
) *Step {
	return HostStep(o, "update-group", Write, target, input, o.Client().Group.Update)
}

// GroupDelete creates a step that runs Group.Delete on the target: remove a group.
func (o *Orchestrator) GroupDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-group", Write, target, name, o.Client().Group.Delete)
}

// CertificateList creates a step that runs Certificate.List on the target: list the certificate authorities.
func (o *Orchestrator) CertificateList(
	target string,
	params osapi.CertificateListParams,
) *Step {
	return HostStep(
		o,
		"list-certificate",
		Read,
		target,
		params,
		paramsInput(o.Client().Certificate.List),
	)
}

// CertificateGet creates a step that runs Certificate.Get on the target: get one certificate authority.
func (o *Orchestrator) CertificateGet(
	target string,
	name string,
) *Step {
	return HostStep(o, "get-certificate", Read, target, name, o.Client().Certificate.Get)
}

// CertificateCreate creates a step that runs Certificate.Create on the target: add a certificate authority to.
func (o *Orchestrator) CertificateCreate(
	target string,
	input osapi.CertificateCreateInput,
) *Step {
	return HostStep(o, "create-certificate", Write, target, input, o.Client().Certificate.Create)
}

// CertificateUpdate creates a step that runs Certificate.Update on the target: write a certificate authority.
func (o *Orchestrator) CertificateUpdate(
	target string,
	input osapi.CertificateUpdateInput,
) *Step {
	return HostStep(o, "update-certificate", Write, target, input, o.Client().Certificate.Update)
}

// CertificateDelete creates a step that runs Certificate.Delete on the target: remove a certificate.
func (o *Orchestrator) CertificateDelete(
	target string,
	name string,
) *Step {
	return HostStep(o, "delete-certificate", Write, target, name, o.Client().Certificate.Delete)
}

// ProcessList creates a step that runs Process.List on the target: list the processes of the host.
func (o *Orchestrator) ProcessList(
	target string,
	params osapi.ProcessListParams,
) *Step {
	return HostStep(o, "list-process", Read, target, params, paramsInput(o.Client().Process.List))
}

// ProcessGet creates a step that runs Process.Get on the target: get one process.
func (o *Orchestrator) ProcessGet(
	target string,
	pid int,
) *Step {
	return HostStep(o, "get-process", Read, target, pid, o.Client().Process.Get)
}

// ProcessSignal creates a step that runs Process.Signal on the target: send a signal to a process.
func (o *Orchestrator) ProcessSignal(
	target string,
	input osapi.ProcessSignalInput,
) *Step {
	return HostStep(o, "signal-process", UnsafeWrite, target, input, o.Client().Process.Signal)
}

// PowerReboot creates a step that runs Power.Reboot on the target: reboot the host.
func (o *Orchestrator) PowerReboot(
	target string,
	input osapi.PowerRebootInput,
) *Step {
	return HostStep(o, "reboot-power", UnsafeWrite, target, input, o.Client().Power.Reboot)
}

// PowerShutdown creates a step that runs Power.Shutdown on the target: shut the host down.
func (o *Orchestrator) PowerShutdown(
	target string,
	input osapi.PowerShutdownInput,
) *Step {
	return HostStep(o, "shutdown-power", UnsafeWrite, target, input, o.Client().Power.Shutdown)
}

// LogList creates a step that runs Log.List on the target: list the entries of the journal.
func (o *Orchestrator) LogList(
	target string,
	params osapi.LogListParams,
) *Step {
	return HostStep(o, "list-log", Read, target, params, paramsInput(o.Client().Log.List))
}

// LogSourceList creates a step that runs LogSource.List on the target: list the sources of the journal.
func (o *Orchestrator) LogSourceList(
	target string,
	params osapi.LogSourceListParams,
) *Step {
	return HostStep(
		o,
		"list-log-source",
		Read,
		target,
		params,
		paramsInput(o.Client().LogSource.List),
	)
}
