package test

import (
	"strings"

	"github.com/gruntwork-io/terratest/modules/helm"
	"github.com/gruntwork-io/terratest/modules/k8s"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/validation"
)

func (s *TemplateTest) TestDeploymentNamespace() {
	s.assertTemplateNamespaces("Deployment", "templates/deployment.yaml", nil)
}

func (s *TemplateTest) TestDeploymentConfigMapRefRespectsFullnameOverride() {
	options := &helm.Options{
		SetValues: map[string]string{
			"fullnameOverride": "my-custom-relay",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// Check that the envFrom configMapRef uses the fullnameOverride
	configMapRef := deployment.Spec.Template.Spec.Containers[0].EnvFrom[0].ConfigMapRef
	s.Require().NotNil(configMapRef)
	s.Require().Equal("my-custom-relay-config", configMapRef.Name)

	// Check that the volume's configMap reference uses the fullnameOverride
	configVolume := deployment.Spec.Template.Spec.Volumes[0]
	s.Require().NotNil(configVolume.ConfigMap)
	s.Require().Equal("my-custom-relay-config", configVolume.ConfigMap.Name)
}

func (s *TemplateTest) TestDeploymentConfigMapRefIncludesReleaseNameByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// The release name is "ld-relay-test", so the configMap references should include it
	configMapRef := deployment.Spec.Template.Spec.Containers[0].EnvFrom[0].ConfigMapRef
	s.Require().NotNil(configMapRef)
	s.Require().Contains(configMapRef.Name, s.Release)

	configVolume := deployment.Spec.Template.Spec.Volumes[0]
	s.Require().NotNil(configVolume.ConfigMap)
	s.Require().Contains(configVolume.ConfigMap.Name, s.Release)
}

func (s *TemplateTest) TestCanControlContainerPorts() {
	options := &helm.Options{
		SetValues: map[string]string{
			"service.ports[0].port":       "80",
			"service.ports[0].protocol":   "TCP",
			"service.ports[0].name":       "api",
			"service.ports[0].targetPort": "8080",
			"service.ports[1].port":       "88",
			"service.ports[1].protocol":   "TCP",
			"service.ports[1].name":       "prometheus",
			"service.ports[1].targetPort": "8088",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int32(8080), deployment.Spec.Template.Spec.Containers[0].Ports[0].ContainerPort)
	s.Require().Equal(corev1.Protocol("TCP"), deployment.Spec.Template.Spec.Containers[0].Ports[0].Protocol)
	s.Require().Equal("api", deployment.Spec.Template.Spec.Containers[0].Ports[0].Name)

	s.Require().Equal(int32(8088), deployment.Spec.Template.Spec.Containers[0].Ports[1].ContainerPort)
	s.Require().Equal(corev1.Protocol("TCP"), deployment.Spec.Template.Spec.Containers[0].Ports[1].Protocol)
	s.Require().Equal("prometheus", deployment.Spec.Template.Spec.Containers[0].Ports[1].Name)
}

func (s *TemplateTest) TestCanSetEnvironmentVariablesUsingEnvironmentVariables() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.environmentVariables[0].name":                         "RUNNING_HOST",
			"relay.environmentVariables[0].valueFrom.fieldRef.fieldPath": "status.hostIP",
			"relay.environmentVariables[1].name":                         "ENVIRONMENT",
			"relay.environmentVariables[1].value":                        "production",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("RUNNING_HOST", deployment.Spec.Template.Spec.Containers[0].Env[0].Name)
	s.Require().Equal("status.hostIP", deployment.Spec.Template.Spec.Containers[0].Env[0].ValueFrom.FieldRef.FieldPath)

	s.Require().Equal("ENVIRONMENT", deployment.Spec.Template.Spec.Containers[0].Env[1].Name)
	s.Require().Equal("production", deployment.Spec.Template.Spec.Containers[0].Env[1].Value)
}

func (s *TemplateTest) TestCanSetEnvironmentVariablesFromSecrets() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.secrets[0].envName":    "LD_ENV_Production",
			"relay.secrets[0].secretKey":  "ld-relay",
			"relay.secrets[0].secretName": "sdk-key",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("LD_ENV_Production", deployment.Spec.Template.Spec.Containers[0].Env[0].Name)
	s.Require().Equal("ld-relay", deployment.Spec.Template.Spec.Containers[0].Env[0].ValueFrom.SecretKeyRef.Key)
	s.Require().Equal("sdk-key", deployment.Spec.Template.Spec.Containers[0].Env[0].ValueFrom.SecretKeyRef.Name)
}

func (s *TemplateTest) TestCanSetEnvironmentVariablesFromEnvFromSecrets() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.envFromSecret": "ld-relay-test-secret-environment-variables",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("ld-relay-test-secret-environment-variables", deployment.Spec.Template.Spec.Containers[0].EnvFrom[0].SecretRef.Name)
	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].EnvFrom, 2)
}

func (s *TemplateTest) TestNotSetEnvironmentVariablesFromEnvFromSecrets() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].EnvFrom, 1)
}

func (s *TemplateTest) TestCanMountSecretsAsVolumes() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.secrets[0].volumePath": "my-secret-path",
			"relay.secrets[0].secretKey":  "ld-relay",
			"relay.secrets[0].secretName": "sdk-key",
			"relay.secrets[1].volumePath": "my-second-secret-path",
			"relay.secrets[1].secretKey":  "id",
			"relay.secrets[1].secretName": "application-info",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(0, len(deployment.Spec.Template.Spec.Containers[0].Env))

	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].VolumeMounts, 2)
	s.Require().Equal("ld-relay-projected-volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)
	s.Require().Equal("/mnt/secrets/", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].MountPath)

	s.Require().Len(deployment.Spec.Template.Spec.Volumes, 3)

	volume := deployment.Spec.Template.Spec.Volumes[1]
	s.Require().Equal("ld-relay-projected-volume", volume.Name)

	s.Require().Len(volume.Projected.Sources, 2)
	s.Require().Equal("sdk-key", volume.Projected.Sources[0].Secret.Name)
	s.Require().Equal("ld-relay", volume.Projected.Sources[0].Secret.Items[0].Key)
	s.Require().Equal("my-secret-path", volume.Projected.Sources[0].Secret.Items[0].Path)

	s.Require().Equal("application-info", volume.Projected.Sources[1].Secret.Name)
	s.Require().Equal("id", volume.Projected.Sources[1].Secret.Items[0].Key)
	s.Require().Equal("my-second-secret-path", volume.Projected.Sources[1].Secret.Items[0].Path)
}

func (s *TemplateTest) TestCanLoadConfigFromVolume() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.volume.config": "my-new-config.config",
			"relay.volume.definition.persistentVolumeClaim.claimName": "ld-relay-pvc",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("ld-relay-config", deployment.Spec.Template.Spec.Volumes[0].Name)

	s.Require().Equal("ld-relay-volume", deployment.Spec.Template.Spec.Volumes[1].Name)
	s.Require().Equal("ld-relay-pvc", deployment.Spec.Template.Spec.Volumes[1].PersistentVolumeClaim.ClaimName)

	s.Require().Equal("ld-relay-volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)
	s.Require().Equal("/mnt/volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].MountPath)

	expectedCommand := []string{
		"/usr/bin/ldr",
		"--config",
		"/mnt/volume/my-new-config.config",
		"--allow-missing-file",
		"--from-env",
	}
	s.Require().Equal(expectedCommand, deployment.Spec.Template.Spec.Containers[0].Command)
}

func (s *TemplateTest) TestCanEnableOfflineMode() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.volume.offline": "relay-file.tar.gz",
			"relay.volume.definition.persistentVolumeClaim.claimName": "ld-relay-pvc",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("ld-relay-config", deployment.Spec.Template.Spec.Volumes[0].Name)

	s.Require().Equal("ld-relay-volume", deployment.Spec.Template.Spec.Volumes[1].Name)
	s.Require().Equal("ld-relay-pvc", deployment.Spec.Template.Spec.Volumes[1].PersistentVolumeClaim.ClaimName)

	s.Require().Equal("ld-relay-volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)
	s.Require().Equal("/mnt/volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].MountPath)

	s.Require().Equal("FILE_DATA_SOURCE", deployment.Spec.Template.Spec.Containers[0].Env[0].Name)
	s.Require().Equal("/mnt/volume/relay-file.tar.gz", deployment.Spec.Template.Spec.Containers[0].Env[0].Value)
}

func (s *TemplateTest) TestCanSetPodAnnotations() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.annotations.first-annotation":  "example-value-one",
			"pod.annotations.second-annotation": "example-value-two",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("example-value-one", deployment.Spec.Template.Annotations["first-annotation"])
	s.Require().Equal("example-value-two", deployment.Spec.Template.Annotations["second-annotation"])
}

func (s *TemplateTest) TestCanSetPodLabels() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.labels.first-label":  "example-value-one",
			"pod.labels.second-label": "example-value-two",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("example-value-one", deployment.Spec.Template.Labels["first-label"])
	s.Require().Equal("example-value-two", deployment.Spec.Template.Labels["second-label"])
}

func (s *TemplateTest) TestCanSetPodSecurityContext() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.securityContext.runAsUser":  "1000",
			"pod.securityContext.runAsGroup": "2000",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int64(1000), *deployment.Spec.Template.Spec.SecurityContext.RunAsUser)
	s.Require().Equal(int64(2000), *deployment.Spec.Template.Spec.SecurityContext.RunAsGroup)
}

func (s *TemplateTest) TestProbesDefaultToSaneValues() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}
	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	var none corev1.URIScheme = ""
	s.Require().Equal("/status", deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal("api", deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Port.String())
	s.Require().Equal(none, deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Scheme)

	s.Require().Equal(
		"/status?expect=environments[count]!=0&expect=environments[*].connectionStatus.state!=INITIALIZING&expect=environments[*].dataStoreStatus.state!=INITIALIZING",
		deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal("api", deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Port.String())
	s.Require().Equal(none, deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Scheme)
}

func (s *TemplateTest) TestCanAffectHttpGetProbes() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.livenessProbe.httpGet.path":   "/liveness",
			"relay.livenessProbe.httpGet.port":   "8000",
			"relay.livenessProbe.httpGet.scheme": "HTTPS",

			"relay.readinessProbe.httpGet.path":   "/readiness",
			"relay.readinessProbe.httpGet.port":   "9000",
			"relay.readinessProbe.httpGet.scheme": "HTTPS",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("/liveness", deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal(int(8000), deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Port.IntValue())
	s.Require().Equal(corev1.URISchemeHTTPS, deployment.Spec.Template.Spec.Containers[0].LivenessProbe.ProbeHandler.HTTPGet.Scheme)

	s.Require().Equal("/readiness", deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal(int(9000), deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Port.IntValue())
	s.Require().Equal(corev1.URISchemeHTTPS, deployment.Spec.Template.Spec.Containers[0].ReadinessProbe.ProbeHandler.HTTPGet.Scheme)
}

func (s *TemplateTest) TestStartupProbeIsDisabledByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Nil(deployment.Spec.Template.Spec.Containers[0].StartupProbe)
}

func (s *TemplateTest) TestCanSetStartupProbe() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.startupProbe.httpGet.path":        "/status",
			"relay.startupProbe.httpGet.port":        "api",
			"relay.startupProbe.initialDelaySeconds": "5",
			"relay.startupProbe.periodSeconds":       "10",
			"relay.startupProbe.failureThreshold":    "30",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().NotNil(deployment.Spec.Template.Spec.Containers[0].StartupProbe)
	s.Require().Equal("/status", deployment.Spec.Template.Spec.Containers[0].StartupProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal("api", deployment.Spec.Template.Spec.Containers[0].StartupProbe.ProbeHandler.HTTPGet.Port.String())
	s.Require().Equal(int32(5), deployment.Spec.Template.Spec.Containers[0].StartupProbe.InitialDelaySeconds)
	s.Require().Equal(int32(10), deployment.Spec.Template.Spec.Containers[0].StartupProbe.PeriodSeconds)
	s.Require().Equal(int32(30), deployment.Spec.Template.Spec.Containers[0].StartupProbe.FailureThreshold)
}

func (s *TemplateTest) TestCanSetStartupProbeWithHTTPS() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.startupProbe.httpGet.path":   "/status",
			"relay.startupProbe.httpGet.port":   "8030",
			"relay.startupProbe.httpGet.scheme": "HTTPS",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().NotNil(deployment.Spec.Template.Spec.Containers[0].StartupProbe)
	s.Require().Equal("/status", deployment.Spec.Template.Spec.Containers[0].StartupProbe.ProbeHandler.HTTPGet.Path)
	s.Require().Equal(int(8030), deployment.Spec.Template.Spec.Containers[0].StartupProbe.ProbeHandler.HTTPGet.Port.IntValue())
	s.Require().Equal(corev1.URISchemeHTTPS, deployment.Spec.Template.Spec.Containers[0].StartupProbe.ProbeHandler.HTTPGet.Scheme)
}

func (s *TemplateTest) TestCanDisableProbes() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.livenessProbe":  "null",
			"relay.readinessProbe": "null",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Nil(deployment.Spec.Template.Spec.Containers[0].LivenessProbe)
	s.Require().Nil(deployment.Spec.Template.Spec.Containers[0].ReadinessProbe)
}

func (s *TemplateTest) TestCanSetSingleTopologySpreadConstraint() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.topologySpreadConstraints[0].maxSkew":           "1",
			"pod.topologySpreadConstraints[0].topologyKey":       "topology.kubernetes.io/zone",
			"pod.topologySpreadConstraints[0].whenUnsatisfiable": "DoNotSchedule",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int32(1), deployment.Spec.Template.Spec.TopologySpreadConstraints[0].MaxSkew)
	s.Require().Equal("topology.kubernetes.io/zone", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].TopologyKey)
	s.Require().Equal(corev1.UnsatisfiableConstraintAction("DoNotSchedule"), deployment.Spec.Template.Spec.TopologySpreadConstraints[0].WhenUnsatisfiable)
	s.Require().Equal("ld-relay", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].LabelSelector.MatchLabels["app.kubernetes.io/name"])
	s.Require().Equal("ld-relay-test", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].LabelSelector.MatchLabels["app.kubernetes.io/instance"])
}

func (s *TemplateTest) TestCanSetMultipleTopologySpreadConstraints() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.topologySpreadConstraints[0].maxSkew":                                "1",
			"pod.topologySpreadConstraints[0].topologyKey":                            "topology.kubernetes.io/zone",
			"pod.topologySpreadConstraints[0].whenUnsatisfiable":                      "DoNotSchedule",
			"pod.topologySpreadConstraints[1].maxSkew":                                "1",
			"pod.topologySpreadConstraints[1].topologyKey":                            "topology.kubernetes.io/region",
			"pod.topologySpreadConstraints[1].whenUnsatisfiable":                      "ScheduleAnyway",
			"pod.topologySpreadConstraints[1].labelSelector.matchLabels.first-label":  "example-first-label",
			"pod.topologySpreadConstraints[1].labelSelector.matchLabels.second-label": "example-second-label",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int32(1), deployment.Spec.Template.Spec.TopologySpreadConstraints[0].MaxSkew)
	s.Require().Equal("topology.kubernetes.io/zone", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].TopologyKey)
	s.Require().Equal(corev1.UnsatisfiableConstraintAction("DoNotSchedule"), deployment.Spec.Template.Spec.TopologySpreadConstraints[0].WhenUnsatisfiable)
	s.Require().Equal("topology.kubernetes.io/zone", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].TopologyKey)
	s.Require().Equal("ld-relay", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].LabelSelector.MatchLabels["app.kubernetes.io/name"])
	s.Require().Equal("ld-relay-test", deployment.Spec.Template.Spec.TopologySpreadConstraints[0].LabelSelector.MatchLabels["app.kubernetes.io/instance"])

	s.Require().Equal(int32(1), deployment.Spec.Template.Spec.TopologySpreadConstraints[1].MaxSkew)
	s.Require().Equal("topology.kubernetes.io/region", deployment.Spec.Template.Spec.TopologySpreadConstraints[1].TopologyKey)
	s.Require().Equal(corev1.UnsatisfiableConstraintAction("ScheduleAnyway"), deployment.Spec.Template.Spec.TopologySpreadConstraints[1].WhenUnsatisfiable)
	s.Require().Equal("example-first-label", deployment.Spec.Template.Spec.TopologySpreadConstraints[1].LabelSelector.MatchLabels["first-label"])
	s.Require().Equal("example-second-label", deployment.Spec.Template.Spec.TopologySpreadConstraints[1].LabelSelector.MatchLabels["second-label"])
	s.Require().Empty(deployment.Spec.Template.Spec.TopologySpreadConstraints[1].LabelSelector.MatchLabels["app.kubernetes.io/name"])
	s.Require().Empty(deployment.Spec.Template.Spec.TopologySpreadConstraints[1].LabelSelector.MatchLabels["app.kubernetes.io/instance"])
}

func (s *TemplateTest) TestCanSetPriorityClassName() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.priorityClassName": "high-priority",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("high-priority", deployment.Spec.Template.Spec.PriorityClassName)
	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].EnvFrom, 1)
}

func (s *TemplateTest) TestNotSetPriorityClassName() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}
	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment

	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Template.Spec.PriorityClassName)
	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].EnvFrom, 1)
}

func (s *TemplateTest) TestLifecycleHooksDefaultToEmpty() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Template.Spec.Containers[0].Lifecycle)
}

func (s *TemplateTest) TestCanSetLifecycleHooks() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.lifecycle.preStop.sleep.seconds": "60",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int64(60), deployment.Spec.Template.Spec.Containers[0].Lifecycle.PreStop.Sleep.Seconds)
}

func (s *TemplateTest) TestCanSetTerminationGracePeriodSeconds() {
	options := &helm.Options{
		SetValues: map[string]string{
			"terminationGracePeriodSeconds": "60",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(int64(60), *deployment.Spec.Template.Spec.TerminationGracePeriodSeconds)
}

func (s *TemplateTest) TestNotSetTerminationGracePeriodSeconds() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}
	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment

	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Template.Spec.TerminationGracePeriodSeconds)
}

func (s *TemplateTest) TestCanSetCommonLabels() {
	options := &helm.Options{
		SetValues: map[string]string{
			"commonLabels.environment": "production",
			"commonLabels.team":        "platform",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal("production", deployment.Spec.Template.Labels["environment"])
	s.Require().Equal("platform", deployment.Spec.Template.Labels["team"])
}

func (s *TemplateTest) TestCanOverrideCommand() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.command[0]": "/custom/bin/relay",
			"relay.command[1]": "--custom-flag",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	expectedCommand := []string{"/custom/bin/relay", "--custom-flag"}
	s.Require().Equal(expectedCommand, deployment.Spec.Template.Spec.Containers[0].Command)
}

func (s *TemplateTest) TestCommandOverridesTakePrecedenceOverVolumeConfig() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.volume.config": "my-config.config",
			"relay.volume.definition.persistentVolumeClaim.claimName": "ld-relay-pvc",
			"relay.command[0]": "/custom/bin/relay",
			"relay.command[1]": "--custom-flag",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// When relay.command is set, it should override the default volume.config command generation
	expectedCommand := []string{"/custom/bin/relay", "--custom-flag"}
	s.Require().Equal(expectedCommand, deployment.Spec.Template.Spec.Containers[0].Command)
}

func (s *TemplateTest) TestCanSetArgs() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.args[0]": "--verbose",
			"relay.args[1]": "--debug",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	expectedArgs := []string{"--verbose", "--debug"}
	s.Require().Equal(expectedArgs, deployment.Spec.Template.Spec.Containers[0].Args)
}

func (s *TemplateTest) TestCanAddExtraVolumes() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.extraVolumes[0].name":              "custom-config",
			"relay.extraVolumes[0].configMap.name":    "my-custom-config",
			"relay.extraVolumes[1].name":              "custom-secret",
			"relay.extraVolumes[1].secret.secretName": "my-secret",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// Config volume + 2 extra volumes + /tmp volume
	s.Require().Len(deployment.Spec.Template.Spec.Volumes, 4)

	// Check the extra volumes
	s.Require().Equal("custom-config", deployment.Spec.Template.Spec.Volumes[1].Name)
	s.Require().Equal("my-custom-config", deployment.Spec.Template.Spec.Volumes[1].ConfigMap.Name)

	s.Require().Equal("custom-secret", deployment.Spec.Template.Spec.Volumes[2].Name)
	s.Require().Equal("my-secret", deployment.Spec.Template.Spec.Volumes[2].Secret.SecretName)
}

func (s *TemplateTest) TestCanAddExtraVolumeMounts() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.extraVolumeMounts[0].name":      "custom-mount",
			"relay.extraVolumeMounts[0].mountPath": "/mnt/custom",
			"relay.extraVolumeMounts[0].readOnly":  "true",
			"relay.extraVolumeMounts[1].name":      "another-mount",
			"relay.extraVolumeMounts[1].mountPath": "/mnt/another",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// 2 extra volume mounts + /tmp mount
	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].VolumeMounts, 3)

	s.Require().Equal("custom-mount", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)
	s.Require().Equal("/mnt/custom", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].MountPath)
	s.Require().True(deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].ReadOnly)

	s.Require().Equal("another-mount", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[1].Name)
	s.Require().Equal("/mnt/another", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[1].MountPath)
	s.Require().False(deployment.Spec.Template.Spec.Containers[0].VolumeMounts[1].ReadOnly)
}

func (s *TemplateTest) TestExtraVolumeMountsWorkWithDefaultVolumes() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.volume.config": "my-config.config",
			"relay.volume.definition.persistentVolumeClaim.claimName": "ld-relay-pvc",
			"relay.extraVolumeMounts[0].name":                         "custom-mount",
			"relay.extraVolumeMounts[0].mountPath":                    "/mnt/custom",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// Default volume mount + extra volume mount + /tmp mount
	s.Require().Len(deployment.Spec.Template.Spec.Containers[0].VolumeMounts, 3)

	s.Require().Equal("ld-relay-volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].Name)
	s.Require().Equal("/mnt/volume", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[0].MountPath)

	s.Require().Equal("custom-mount", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[1].Name)
	s.Require().Equal("/mnt/custom", deployment.Spec.Template.Spec.Containers[0].VolumeMounts[1].MountPath)
}

func (s *TemplateTest) TestCanAddInitContainers() {
	options := &helm.Options{
		SetValues: map[string]string{
			"relay.initContainers[0].name":       "init-config",
			"relay.initContainers[0].image":      "busybox:1.28",
			"relay.initContainers[0].command[0]": "sh",
			"relay.initContainers[0].command[1]": "-c",
			"relay.initContainers[0].command[2]": "echo Initializing...",
			"relay.initContainers[1].name":       "wait-for-db",
			"relay.initContainers[1].image":      "busybox:1.28",
			"relay.initContainers[1].command[0]": "sh",
			"relay.initContainers[1].command[1]": "-c",
			"relay.initContainers[1].command[2]": "until nc -z db 5432; do sleep 1; done",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Len(deployment.Spec.Template.Spec.InitContainers, 2)

	s.Require().Equal("init-config", deployment.Spec.Template.Spec.InitContainers[0].Name)
	s.Require().Equal("busybox:1.28", deployment.Spec.Template.Spec.InitContainers[0].Image)
	s.Require().Equal([]string{"sh", "-c", "echo Initializing..."}, deployment.Spec.Template.Spec.InitContainers[0].Command)

	s.Require().Equal("wait-for-db", deployment.Spec.Template.Spec.InitContainers[1].Name)
	s.Require().Equal("busybox:1.28", deployment.Spec.Template.Spec.InitContainers[1].Image)
	s.Require().Equal([]string{"sh", "-c", "until nc -z db 5432; do sleep 1; done"}, deployment.Spec.Template.Spec.InitContainers[1].Command)
}

func (s *TemplateTest) TestNoInitContainersByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Template.Spec.InitContainers)
}

func (s *TemplateTest) TestRollingUpdateStrategyNotSetByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Strategy.Type)
}

func (s *TemplateTest) TestRevisionHistoryLimitNotSetByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Nil(deployment.Spec.RevisionHistoryLimit)
}

func (s *TemplateTest) TestCanSetRevisionHistoryLimit() {
	options := &helm.Options{
		SetValues: map[string]string{
			"deployment.revisionHistoryLimit": "3",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().NotNil(deployment.Spec.RevisionHistoryLimit)
	s.Require().Equal(int32(3), *deployment.Spec.RevisionHistoryLimit)
}

func (s *TemplateTest) TestCanSetRevisionHistoryLimitToZero() {
	options := &helm.Options{
		SetValues: map[string]string{
			"deployment.revisionHistoryLimit": "0",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	// 0 is a valid value (retain no old ReplicaSets) and must not be treated as unset.
	s.Require().NotNil(deployment.Spec.RevisionHistoryLimit)
	s.Require().Equal(int32(0), *deployment.Spec.RevisionHistoryLimit)
}

func (s *TemplateTest) TestDnsConfigNotSetByDefault() {
	options := &helm.Options{
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Empty(deployment.Spec.Template.Spec.DNSPolicy)
	s.Require().Nil(deployment.Spec.Template.Spec.DNSConfig)
}

func (s *TemplateTest) TestCanSetDnsPolicyAndDnsConfig() {
	options := &helm.Options{
		SetValues: map[string]string{
			"pod.dnsPolicy":                 "None",
			"pod.dnsConfig.nameservers[0]":  "1.1.1.1",
			"pod.dnsConfig.searches[0]":     "ns1.svc.cluster-domain.example",
			"pod.dnsConfig.options[0].name": "ndots",
		},
		SetStrValues: map[string]string{
			"pod.dnsConfig.options[0].value": "2",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(corev1.DNSPolicy("None"), deployment.Spec.Template.Spec.DNSPolicy)
	s.Require().NotNil(deployment.Spec.Template.Spec.DNSConfig)
	s.Require().Equal([]string{"1.1.1.1"}, deployment.Spec.Template.Spec.DNSConfig.Nameservers)
	s.Require().Equal([]string{"ns1.svc.cluster-domain.example"}, deployment.Spec.Template.Spec.DNSConfig.Searches)
	s.Require().Equal("ndots", deployment.Spec.Template.Spec.DNSConfig.Options[0].Name)
	s.Require().Equal("2", *deployment.Spec.Template.Spec.DNSConfig.Options[0].Value)
}

func (s *TemplateTest) TestCanSetRollingUpdateStrategy() {
	options := &helm.Options{
		SetValues: map[string]string{
			"deployment.strategy.type":                         "RollingUpdate",
			"deployment.strategy.rollingUpdate.maxSurge":       "6",
			"deployment.strategy.rollingUpdate.maxUnavailable": "0",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	s.Require().Equal(appsv1.DeploymentStrategyType("RollingUpdate"), deployment.Spec.Strategy.Type)
	s.Require().NotNil(deployment.Spec.Strategy.RollingUpdate)
	s.Require().Equal("6", deployment.Spec.Strategy.RollingUpdate.MaxSurge.String())
	s.Require().Equal("0", deployment.Spec.Strategy.RollingUpdate.MaxUnavailable.String())
}

func (s *TemplateTest) TestDeploymentVolumeNamesDoNotDependOnReleaseNames() {
	// Volume names only need to be unique within the pod, so the chart uses fixed names. A
	// derived name could exceed the 63-character DNS-1123 label limit volume names have.
	longName := strings.Repeat("a", 63)
	options := &helm.Options{
		SetValues: map[string]string{
			"fullnameOverride": longName,
			"nameOverride":     longName,
			"relay.volume.definition.persistentVolumeClaim.claimName": "ld-relay-pvc",
			"relay.secrets[0].envName":                                "SECRET_VARIABLE",
			"relay.secrets[0].secretName":                             "ld-relay-secret",
			"relay.secrets[0].secretKey":                              "sdk-key",
			"relay.secrets[0].volumePath":                             "my-secret-path",
		},
		KubectlOptions: k8s.NewKubectlOptions("", "", s.Namespace),
	}

	output := helm.RenderTemplate(s.T(), options, s.ChartPath, s.Release, []string{"templates/deployment.yaml"})
	var deployment appsv1.Deployment
	helm.UnmarshalK8SYaml(s.T(), output, &deployment)

	volumes := deployment.Spec.Template.Spec.Volumes
	s.Require().Len(volumes, 4)
	s.Require().Equal("ld-relay-config", volumes[0].Name)
	s.Require().Equal("ld-relay-volume", volumes[1].Name)
	s.Require().Equal("ld-relay-projected-volume", volumes[2].Name)
	s.Require().Equal("ld-relay-tmp", volumes[3].Name)
	for _, v := range volumes {
		s.Require().Empty(validation.IsDNS1123Label(v.Name), "volume name %q", v.Name)
	}

	// The ConfigMap is a namespaced resource, so its name still carries the fullname.
	s.Require().Equal(longName+"-config", volumes[0].ConfigMap.Name)

	mounts := deployment.Spec.Template.Spec.Containers[0].VolumeMounts
	s.Require().Equal(volumes[1].Name, mounts[0].Name)
	s.Require().Equal(volumes[2].Name, mounts[1].Name)
	s.Require().Equal(volumes[3].Name, mounts[2].Name)
}

func (s *TemplateTest) TestSecretReferencesRenderTemplateExpressions() {
	deployment := s.renderDeploymentFromFile("templated_secret_references.yaml")

	container := deployment.Spec.Template.Spec.Containers[0]
	s.Require().Equal(s.Release+"-redis", container.Env[0].ValueFrom.SecretKeyRef.Name)
	s.Require().Equal("redis-password", container.Env[0].ValueFrom.SecretKeyRef.Key)
	s.Require().Equal(s.Release+"-env", container.EnvFrom[0].SecretRef.Name)

	projected := deployment.Spec.Template.Spec.Volumes[1].Projected
	s.Require().NotNil(projected)
	s.Require().Equal(s.Release+"-sdk", projected.Sources[0].Secret.Name)
	s.Require().Equal("redis-password", projected.Sources[0].Secret.Items[0].Key)
}

func (s *TemplateTest) TestEnvironmentVariablesAndExtraVolumesRenderTemplateExpressions() {
	deployment := s.renderDeploymentFromFile("templated_env_and_volumes.yaml")

	container := deployment.Spec.Template.Spec.Containers[0]
	s.Require().Equal(s.Release+"-redis", container.Env[0].ValueFrom.SecretKeyRef.Name)
	s.Require().Equal(s.Release+"-tls", deployment.Spec.Template.Spec.Volumes[1].Secret.SecretName)
	s.Require().Equal("/mnt/"+s.Release, container.VolumeMounts[0].MountPath)
}
