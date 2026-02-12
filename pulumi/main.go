package main

import (
	"fmt"

	appsv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/apps/v1"
	corev1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/core/v1"
	metav1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/meta/v1"
	networkingv1 "github.com/pulumi/pulumi-kubernetes/sdk/v4/go/kubernetes/networking/v1"
	"github.com/pulumi/pulumi-tls/sdk/v5/go/tls"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		// Load configuration
		cfg := config.New(ctx, "")
		namespace := cfg.Get("namespace")
		if namespace == "" {
			namespace = "keycloak"
		}

		keycloakVersion := cfg.Get("keycloakVersion")
		if keycloakVersion == "" {
			keycloakVersion = "23.0"
		}

		adminUsername := cfg.Get("adminUsername")
		if adminUsername == "" {
			adminUsername = "admin"
		}

		adminPassword := cfg.Get("adminPassword")
		if adminPassword == "" {
			adminPassword = "admin123"
		}

		// Create Namespace
		ns, err := corev1.NewNamespace(ctx, "keycloak-namespace", &corev1.NamespaceArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name: pulumi.String(namespace),
			},
		})
		if err != nil {
			return err
		}

		// Create ResourceQuota for the namespace
		_, err = corev1.NewResourceQuota(ctx, "keycloak-quota", &corev1.ResourceQuotaArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Namespace: ns.Metadata.Name(),
			},
			Spec: &corev1.ResourceQuotaSpecArgs{
				Hard: pulumi.StringMap{
					"requests.cpu":    pulumi.String("1"),
					"requests.memory": pulumi.String("2Gi"),
					"limits.cpu":      pulumi.String("2"),
					"limits.memory":   pulumi.String("4Gi"),
					"pods":            pulumi.String("5"),
				},
			},
		})
		if err != nil {
			return err
		}

		// Generate TLS Certificate for HTTPS
		privateKey, err := tls.NewPrivateKey(ctx, "keycloak-private-key", &tls.PrivateKeyArgs{
			Algorithm: pulumi.String("RSA"),
			RsaBits:   pulumi.Int(2048),
		})
		if err != nil {
			return err
		}

		cert, err := tls.NewSelfSignedCert(ctx, "keycloak-cert", &tls.SelfSignedCertArgs{
			PrivateKeyPem: privateKey.PrivateKeyPem,
			Subject: &tls.SelfSignedCertSubjectArgs{
				CommonName: pulumi.String("keycloak.local"),
			},
			ValidityPeriodHours: pulumi.Int(8760), // 1 year
			AllowedUses: pulumi.StringArray{
				pulumi.String("key_encipherment"),
				pulumi.String("digital_signature"),
				pulumi.String("server_auth"),
			},
			DnsNames: pulumi.StringArray{
				pulumi.String("keycloak.local"),
			},
		})
		if err != nil {
			return err
		}

		// Create TLS Secret
		tlsSecret, err := corev1.NewSecret(ctx, "keycloak-tls-secret", &corev1.SecretArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String("keycloak-tls-secret"),
				Namespace: ns.Metadata.Name(),
			},
			Type: pulumi.String("kubernetes.io/tls"),
			StringData: pulumi.StringMap{
				"tls.key": privateKey.PrivateKeyPem,
				"tls.crt": cert.CertPem,
			},
		})
		if err != nil {
			return err
		}

		// Create NetworkPolicy to restrict traffic
		_, err = networkingv1.NewNetworkPolicy(ctx, "keycloak-network-policy", &networkingv1.NetworkPolicyArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Namespace: ns.Metadata.Name(),
			},
			Spec: &networkingv1.NetworkPolicySpecArgs{
				PodSelector: &metav1.LabelSelectorArgs{
					MatchLabels: pulumi.StringMap{"app": pulumi.String("keycloak")},
				},
				PolicyTypes: pulumi.StringArray{
					pulumi.String("Ingress"),
				},
				Ingress: networkingv1.NetworkPolicyIngressRuleArray{
					&networkingv1.NetworkPolicyIngressRuleArgs{
						From: networkingv1.NetworkPolicyPeerArray{
							&networkingv1.NetworkPolicyPeerArgs{
								NamespaceSelector: &metav1.LabelSelectorArgs{
									MatchLabels: pulumi.StringMap{"kubernetes.io/metadata.name": pulumi.String("kube-system")},
								},
								PodSelector: &metav1.LabelSelectorArgs{
									MatchLabels: pulumi.StringMap{"app.kubernetes.io/name": pulumi.String("traefik")},
								},
							},
						},
						Ports: networkingv1.NetworkPolicyPortArray{
							&networkingv1.NetworkPolicyPortArgs{
								Protocol: pulumi.String("TCP"),
								Port:     pulumi.Int(8080),
							},
							&networkingv1.NetworkPolicyPortArgs{
								Protocol: pulumi.String("TCP"),
								Port:     pulumi.Int(8443),
							},
						},
					},
				},
			},
		})
		if err != nil {
			return err
		}

		// Create Secret for admin credentials
		adminSecret, err := corev1.NewSecret(ctx, "keycloak-admin-secret", &corev1.SecretArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String("keycloak-admin-secret"),
				Namespace: ns.Metadata.Name(),
			},
			StringData: pulumi.StringMap{
				"username": pulumi.String(adminUsername),
				"password": pulumi.String(adminPassword),
			},
			Type: pulumi.String("Opaque"),
		})
		if err != nil {
			return err
		}

		// Create Keycloak Deployment
		appLabels := pulumi.StringMap{
			"app":     pulumi.String("keycloak"),
			"version": pulumi.String("hardened-v2"),
		}

		deployment, err := appsv1.NewDeployment(ctx, "keycloak-deployment", &appsv1.DeploymentArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String("keycloak"),
				Namespace: ns.Metadata.Name(),
				Labels:    appLabels,
			},
			Spec: &appsv1.DeploymentSpecArgs{
				Replicas: pulumi.Int(1),
				Selector: &metav1.LabelSelectorArgs{
					MatchLabels: appLabels,
				},
				Template: &corev1.PodTemplateSpecArgs{
					Metadata: &metav1.ObjectMetaArgs{
						Labels: appLabels,
					},
					Spec: &corev1.PodSpecArgs{
						Containers: corev1.ContainerArray{
							&corev1.ContainerArgs{
								Name:  pulumi.String("keycloak"),
								Image: pulumi.String(fmt.Sprintf("quay.io/keycloak/keycloak:%s", keycloakVersion)),
								Args: pulumi.StringArray{
									pulumi.String("start-dev"),
								},
								Env: corev1.EnvVarArray{
									&corev1.EnvVarArgs{
										Name: pulumi.String("KEYCLOAK_ADMIN"),
										ValueFrom: &corev1.EnvVarSourceArgs{
											SecretKeyRef: &corev1.SecretKeySelectorArgs{
												Name: adminSecret.Metadata.Name(),
												Key:  pulumi.String("username"),
											},
										},
									},
									&corev1.EnvVarArgs{
										Name: pulumi.String("KEYCLOAK_ADMIN_PASSWORD"),
										ValueFrom: &corev1.EnvVarSourceArgs{
											SecretKeyRef: &corev1.SecretKeySelectorArgs{
												Name: adminSecret.Metadata.Name(),
												Key:  pulumi.String("password"),
											},
										},
									},
									&corev1.EnvVarArgs{
										Name:  pulumi.String("KC_PROXY"),
										Value: pulumi.String("edge"),
									},
									&corev1.EnvVarArgs{
										Name:  pulumi.String("KC_HEALTH_ENABLED"),
										Value: pulumi.String("true"),
									},
									&corev1.EnvVarArgs{
										Name:  pulumi.String("KC_METRICS_ENABLED"),
										Value: pulumi.String("true"),
									},
								},
								Ports: corev1.ContainerPortArray{
									&corev1.ContainerPortArgs{
										Name:          pulumi.String("http"),
										ContainerPort: pulumi.Int(8080),
										Protocol:      pulumi.String("TCP"),
									},
									&corev1.ContainerPortArgs{
										Name:          pulumi.String("https"),
										ContainerPort: pulumi.Int(8443),
										Protocol:      pulumi.String("TCP"),
									},
								},
								ReadinessProbe: &corev1.ProbeArgs{
									HttpGet: &corev1.HTTPGetActionArgs{
										Path: pulumi.String("/health/ready"),
										Port: pulumi.Int(8080),
									},
									InitialDelaySeconds: pulumi.Int(60),
									PeriodSeconds:       pulumi.Int(10),
								},
								LivenessProbe: &corev1.ProbeArgs{
									HttpGet: &corev1.HTTPGetActionArgs{
										Path: pulumi.String("/health/live"),
										Port: pulumi.Int(8080),
									},
									InitialDelaySeconds: pulumi.Int(90),
									PeriodSeconds:       pulumi.Int(10),
								},
								Resources: &corev1.ResourceRequirementsArgs{
									Requests: pulumi.StringMap{
										"memory": pulumi.String("512Mi"),
										"cpu":    pulumi.String("500m"),
									},
									Limits: pulumi.StringMap{
										"memory": pulumi.String("1Gi"),
										"cpu":    pulumi.String("1000m"),
									},
								},
								SecurityContext: &corev1.SecurityContextArgs{
									RunAsNonRoot:             pulumi.Bool(true),
									RunAsUser:                pulumi.Int(1000),
									AllowPrivilegeEscalation: pulumi.Bool(false),
								},
							},
						},
					},
				},
			},
		})
		if err != nil {
			return err
		}

		// Create Service
		service, err := corev1.NewService(ctx, "keycloak-service", &corev1.ServiceArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String("keycloak"),
				Namespace: ns.Metadata.Name(),
				Labels:    appLabels,
			},
			Spec: &corev1.ServiceSpecArgs{
				Type:     pulumi.String("ClusterIP"),
				Selector: appLabels,
				Ports: corev1.ServicePortArray{
					&corev1.ServicePortArgs{
						Name:       pulumi.String("http"),
						Port:       pulumi.Int(8080),
						TargetPort: pulumi.Int(8080),
						Protocol:   pulumi.String("TCP"),
					},
					&corev1.ServicePortArgs{
						Name:       pulumi.String("https"),
						Port:       pulumi.Int(8443),
						TargetPort: pulumi.Int(8443),
						Protocol:   pulumi.String("TCP"),
					},
				},
			},
		})
		if err != nil {
			return err
		}

		// Create Ingress for HTTPS access
		pathTypePrefix := "Prefix"
		_, err = networkingv1.NewIngress(ctx, "keycloak-ingress", &networkingv1.IngressArgs{
			Metadata: &metav1.ObjectMetaArgs{
				Name:      pulumi.String("keycloak"),
				Namespace: ns.Metadata.Name(),
				Annotations: pulumi.StringMap{
					"traefik.ingress.kubernetes.io/router.entrypoints": pulumi.String("websecure"),
					"traefik.ingress.kubernetes.io/router.tls":         pulumi.String("true"),
				},
			},
			Spec: &networkingv1.IngressSpecArgs{
				IngressClassName: pulumi.String("traefik"),
				Tls: networkingv1.IngressTLSArray{
					&networkingv1.IngressTLSArgs{
						Hosts:      pulumi.StringArray{pulumi.String("keycloak.local")},
						SecretName: tlsSecret.Metadata.Name().Elem(),
					},
				},
				Rules: networkingv1.IngressRuleArray{
					&networkingv1.IngressRuleArgs{
						Host: pulumi.String("keycloak.local"),
						Http: &networkingv1.HTTPIngressRuleValueArgs{
							Paths: networkingv1.HTTPIngressPathArray{
								&networkingv1.HTTPIngressPathArgs{
									Path:     pulumi.String("/"),
									PathType: pulumi.String(pathTypePrefix),
									Backend: &networkingv1.IngressBackendArgs{
										Service: &networkingv1.IngressServiceBackendArgs{
											Name: service.Metadata.Name().Elem(),
											Port: &networkingv1.ServiceBackendPortArgs{
												Number: pulumi.Int(8080),
											},
										},
									},
								},
							},
						},
					},
				},
			},
		})
		if err != nil {
			return err
		}

		// Export outputs
		ctx.Export("namespaceName", ns.Metadata.Name())
		ctx.Export("deploymentName", deployment.Metadata.Name())
		ctx.Export("serviceName", service.Metadata.Name())
		ctx.Export("keycloakURL", pulumi.String("https://keycloak.local:8443"))
		ctx.Export("adminUsername", pulumi.String(adminUsername))
		ctx.Export("adminPassword", pulumi.String(adminPassword))

		return nil
	})
}
