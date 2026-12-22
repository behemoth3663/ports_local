PORTNAME=	terraform
PORTVERSION=	1.9.8
DISTVERSIONPREFIX=	v
PORTREVISION=	20261222
CATEGORIES=	local sysutils
PKGNAMESUFFIX=	-${PORTVERSION:R}

MAINTAINER= 	dutra@FreeBSD.org
COMMENT=	Provides a common configuration to launch infrastructure
WWW=		https://terraform.io/ https://github.com/hashicorp/terraform/tree/${DISTVERSIONFULL}

BUILD_DEPENDS+=	ast:local/ast
BUILD_DEPENDS+=	garble:local/garble

USES=		go:modules

LICENSE_NAME=   Business Source License 1.1
LICENSE_PERMS=	dist-mirror pkg-mirror pkg-sell auto-accept

USE_GITHUB=	yes
GH_ACCOUNT=	hashicorp

PLIST_FILES=	bin/${PORTNAME}${PKGNAMESUFFIX} \
		bin/${PORTNAME}-${PORTVERSION}

JQ_GETVER_EXPR=	[.[].name | gsub("^[a-z]+";"") | \
		select(test("^${PORTVERSION:C/[^.]+$/[0-9]+/:S/./\\\\./g}$$"; \
		"n"))][0]

CGO_ENABLED=	0
GO_BUILDFLAGS+=	-tags grpcnotrace
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X github.com/${GH_ACCOUNT}/${GH_PROJECT}/version.rawVersion=${PORTVERSION}
GO_LDFLAGS+=	-X github.com/${GH_ACCOUNT}/${GH_PROJECT}/version.Version=${PORTVERSION}
GO_LDFLAGS+=	-X github.com/${GH_ACCOUNT}/${GH_PROJECT}/version.dev=no
GO_LDFLAGS+=	-X github.com/${GH_ACCOUNT}/${GH_PROJECT}/version.VersionPrerelease=
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

M2T_OFFLINE=	true
.export	M2T_OFFLINE

post-patch: .PHONY .SILENT
	${TEST} ! -d ${WRKSRC}/vendor/github.com/cncf/xds/go/xds \
		|| ${FIND} ${WRKSRC}/vendor/github.com/cncf/xds/go/xds -name '*.go' -type f -exec ${SED} -ri.orig \
			'/^[[:blank:]]+_[[:blank:]]+"buf\.build\/gen\/go\/bufbuild\/protovalidate\/protocolbuffers\/go\/buf\/validate"[[:blank:]]*$$/d' {} \;
	${TEST} ! -d ${WRKSRC}/vendor/github.com/aws \
		|| ${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...

post-install: .PHONY
	${MV} ${STAGEDIR}${PREFIX}/bin/${PORTNAME} ${STAGEDIR}${PREFIX}/bin/${PORTNAME}-${PORTVERSION}
	${INSTALL} -l rs ${STAGEDIR}${PREFIX}/bin/${PORTNAME}-${PORTVERSION} ${STAGEDIR}${PREFIX}/bin/${PORTNAME}${PKGNAMESUFFIX}

pre-deps: .PHONY
	( cd ${WRKSRC} && ${CP} -a go.mod go.mod.orig )
	( cd ${WRKSRC} && ${CP} -a go.sum go.sum.orig )
	( cd ${WRKSRC} && ${GO_CMD} mod edit -replace=github.com/google/gnostic=github.com/google/gnostic@v0.5.7-v3refs )
	( cd ${WRKSRC} && ${GO_CMD} mod edit -replace=github.com/hashicorp/aws-sdk-go-base/v2=github.com/hashicorp/aws-sdk-go-base/v2@v2.0.0-beta.55 )
	( cd ${WRKSRC} && ${GO_CMD} mod edit -replace=github.com/hashicorp/go-getter=github.com/hashicorp/go-getter@v1.7.9 )
	( cd ${WRKSRC} && ${GO_CMD} mod edit -replace=google.golang.org/genproto=google.golang.org/genproto@v0.0.0-20260803160001-6ac0973c030d )
	( cd ${WRKSRC} && ${GO_CMD} mod edit -replace=k8s.io/kube-openapi=k8s.io/kube-openapi@v0.0.0-20220803162953-67bda5d908f1 )
	( cd ${WRKSRC} && ${GO_CMD} get -u=patch )
	( cd ${WRKSRC} && ${GO_CMD} mod tidy -v )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.mod.orig go.mod | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.mod )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.sum.orig go.sum | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.sum )
	${RM} -r ${PATCHDIR}_
	${MV} ${PATCHDIR} ${PATCHDIR}_

clean-unused: .PHONY clean patch
	( cd ${WRKSRC} && ${GO_CMD} mod tidy -v )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.mod.orig go.mod | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.mod )
	( cd ${WRKSRC} && ${SETENV} TZ=UTC ${DIFF} --unified=3 --minimal -- go.sum.orig go.sum | \
		${SED} -e '/^---/s|\.[0-9]* +0000$$| UTC|' -e '/^+++/s|\([[:blank:]][-0-9:.+]*\)*$$||' >${PATCHDIR}/patch-go.sum )
	${RM} -r ${WRKSRC}/vendor
	( ${MAKE} -C ${.CURDIR} gomod-vendor | \
		${GREP} --extended-regexp --invert-match '^(/|=+>|\*+[[:blank:]]+Error)' | \
		${SED} -r -e '/\r$$/d' -e '/^[[:blank:]]+"message":/d' -e '/\\}/d' -e '/^[[:blank:]]*$$/d' \
		> ${.CURDIR}/Makefile.deps )
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}
	${PATCH} --directory ${.CURDIR} < ${.CURDIR}/patch-Makefile.deps
	( ${MAKE} -C ${.CURDIR} makesum )

do-build: .PHONY
	( cd ${GO_WRKSRC} && ${ECHO_MSG} "===>  Building ${PORTNAME} from ." && \
		${SETENVI} ${WRK_ENV} ${MAKE_ENV} ${GO_ENV} GOMAXPROCS=${MAKE_JOBS_NUMBER} GOPROXY=off \
			${LOCALBASE}/bin/garble -tiny build ${GO_BUILDFLAGS} -o ${GO_WRKDIR_BIN}/${PORTNAME} . )

post-deps-all: .PHONY
	${TEST} ! -d ${PATCHDIR}_ || ${MV} ${PATCHDIR}_ ${PATCHDIR}

pre-deps-all: .PHONY
	${CP} ${WRKSRC}/vendor/modules.txt ${PATCHDIR}_
	${RM} ${.CURDIR}/generated.deps.mk
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=google GHT_PROJ=cel-spec GHT_PATH=cel.dev/expr )
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=kubernetes GHT_PROJ=klog GHT_PATH=k8s.io/klog/v2 )
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=kubernetes-sigs GHT_PROJ=json GHT_PATH=sigs.k8s.io/json )
	( ${MAKE} -C ${.CURDIR} make-from-deps GHT_ACNT=kubernetes-sigs GHT_PROJ=structured-merge-diff GHT_PATH=sigs.k8s.io/structured-merge-diff/v4 )

make-from-deps: .PHONY
	@${SED} -rn \
		's|^[[:blank:]]*#[[:blank:]]*::([v0-9.a-f]+):.*/(vendor/${GHT_PATH})[[:blank:]].*$$|GH_TUPLE+=${GHT_ACNT}:${GHT_PROJ}:\1:${GHT_ACNT:tl:S/-/_/g}_${GHT_PROJ:tl:S/-/_/g}/\2|p' \
	${.CURDIR}/Makefile.deps >>${.CURDIR}/generated.deps.mk

.include "${}/etc/make.d/go-deps.mk"
.sinclude "${.CURDIR}/Makefile.deps"

# Azure:azure-sdk-for-go:v59.2.0:azure_azure_sdk_for_go/vendor/github.com/Azure/azure-sdk-for-go
#-Azure:go-autorest:v0.11.27:azure_go_autorest_autorest/vendor/github.com/Azure/go-autorest/autorest
#+Azure:go-autorest:autorest/v0.11.27:azure_go_autorest_autorest
#-Azure:go-autorest:v0.2.1:azure_go_autorest_logger/vendor/github.com/Azure/go-autorest/logger
#-Azure:go-autorest:v0.3.0:azure_go_autorest_date/vendor/github.com/Azure/go-autorest/autorest/date
#-Azure:go-autorest:v0.3.1:azure_go_autorest_validation/vendor/github.com/Azure/go-autorest/autorest/validation
#-Azure:go-autorest:v0.4.0:azure_go_autorest_to/vendor/github.com/Azure/go-autorest/autorest/to
#-Azure:go-autorest:v0.4.4:azure_go_autorest_cli/vendor/github.com/Azure/go-autorest/autorest/azure/cli
#-Azure:go-autorest:v0.6.0:azure_go_autorest_tracing/vendor/github.com/Azure/go-autorest/tracing
#-Azure:go-autorest:v0.9.20:azure_go_autorest_adal/vendor/github.com/Azure/go-autorest/autorest/adal
#+Azure:go-autorest:logger/v0.2.1:azure_go_autorest_logger
#+Azure:go-autorest:autorest/date/v0.3.0:azure_go_autorest_date
#+Azure:go-autorest:autorest/validation/v0.3.1:azure_go_autorest_validation
#+Azure:go-autorest:autorest/to/v0.4.0:azure_go_autorest_to
#+Azure:go-autorest:autorest/azure/cli/v0.4.4:azure_go_autorest_cli
#+Azure:go-autorest:tracing/v0.6.0:azure_go_autorest_tracing
#+Azure:go-autorest:autorest/adal/v0.9.20:azure_go_autorest_adal
GH_TUPLE:=	${GH_TUPLE:C,:([^:]+:[^:/]+)/.*/Azure/go-autorest/(.*),:\2/\1,}

# asaskevich:govalidator:a9d515a09cc2:asaskevich_govalidator/vendor/github.com/asaskevich/govalidator
#-aws:aws-sdk-go-v2:v1.11.20:aws_aws_sdk_go_v2_presigned_url/vendor/github.com/aws/aws-sdk-go-v2/service/internal/presigned-url
#-aws:aws-sdk-go-v2:v1.11.5:aws_aws_sdk_go_v2_accept_encoding/vendor/github.com/aws/aws-sdk-go-v2/service/internal/accept-encoding
#-aws:aws-sdk-go-v2:v1.16.14:aws_aws_sdk_go_v2_imds/vendor/github.com/aws/aws-sdk-go-v2/feature/ec2/imds
#-aws:aws-sdk-go-v2:v1.17.18:aws_aws_sdk_go_v2_s3shared/vendor/github.com/aws/aws-sdk-go-v2/service/internal/s3shared
#-aws:aws-sdk-go-v2:v1.17.22:aws_aws_sdk_go_v2_manager/vendor/github.com/aws/aws-sdk-go-v2/feature/s3/manager
#-aws:aws-sdk-go-v2:v1.17.34:aws_aws_sdk_go_v2_credentials/vendor/github.com/aws/aws-sdk-go-v2/credentials
#-aws:aws-sdk-go-v2:v1.23.0:aws_aws_sdk_go_v2_sso/vendor/github.com/aws/aws-sdk-go-v2/service/sso
#-aws:aws-sdk-go-v2:v1.27.0:aws_aws_sdk_go_v2_ssooidc/vendor/github.com/aws/aws-sdk-go-v2/service/ssooidc
#-aws:aws-sdk-go-v2:v1.27.36:aws_aws_sdk_go_v2_config/vendor/github.com/aws/aws-sdk-go-v2/config
#-aws:aws-sdk-go-v2:v1.3.18:aws_aws_sdk_go_v2_configsources/vendor/github.com/aws/aws-sdk-go-v2/internal/configsources
#-aws:aws-sdk-go-v2:v1.3.18:aws_aws_sdk_go_v2_v4a/vendor/github.com/aws/aws-sdk-go-v2/internal/v4a
#-aws:aws-sdk-go-v2:v1.3.20:aws_aws_sdk_go_v2_checksum/vendor/github.com/aws/aws-sdk-go-v2/service/internal/checksum
# aws:aws-sdk-go-v2:v1.31.0:aws_aws_sdk_go_v2/vendor/github.com/aws/aws-sdk-go-v2
#-aws:aws-sdk-go-v2:v1.31.0:aws_aws_sdk_go_v2_sts/vendor/github.com/aws/aws-sdk-go-v2/service/sts
#-aws:aws-sdk-go-v2:v1.35.0:aws_aws_sdk_go_v2_dynamodb/vendor/github.com/aws/aws-sdk-go-v2/service/dynamodb
#-aws:aws-sdk-go-v2:v1.35.0:aws_aws_sdk_go_v2_sqs/vendor/github.com/aws/aws-sdk-go-v2/service/sqs
#-aws:aws-sdk-go-v2:v1.36.0:aws_aws_sdk_go_v2_iam/vendor/github.com/aws/aws-sdk-go-v2/service/iam
#-aws:aws-sdk-go-v2:v1.6.5:aws_aws_sdk_go_v2_eventstream/vendor/github.com/aws/aws-sdk-go-v2/aws/protocol/eventstream
#-aws:aws-sdk-go-v2:v1.63.0:aws_aws_sdk_go_v2_s3/vendor/github.com/aws/aws-sdk-go-v2/service/s3
#-aws:aws-sdk-go-v2:v1.8.1:aws_aws_sdk_go_v2_ini/vendor/github.com/aws/aws-sdk-go-v2/internal/ini
#-aws:aws-sdk-go-v2:v1.9.19:aws_aws_sdk_go_v2_endpoint_discovery/vendor/github.com/aws/aws-sdk-go-v2/service/internal/endpoint-discovery
#-aws:aws-sdk-go-v2:v2.6.18:aws_aws_sdk_go_v2_v2/vendor/github.com/aws/aws-sdk-go-v2/internal/endpoints/v2
# aws:aws-sdk-go:v1.44.122:aws_aws_sdk_go/vendor/github.com/aws/aws-sdk-go
GH_TUPLE:=	${GH_TUPLE:N*/vendor/github.com/aws/aws-sdk-go-v2/*}

#-google:go-genproto:da73d73af1c5:google_go_genproto_api/vendor/google.golang.org/genproto/googleapis/api
#+google:go-genproto:da73d73af1c5:google_go_genproto_api
GH_TUPLE:=	${GH_TUPLE:S|/vendor/google.golang.org/genproto/googleapis/api$||1}

#-google:go-genproto:da73d73af1c5:google_go_genproto_rpc/vendor/google.golang.org/genproto/googleapis/rpc
#+google:go-genproto:da73d73af1c5:google_go_genproto_rpc
GH_TUPLE:=	${GH_TUPLE:S|/vendor/google.golang.org/genproto/googleapis/rpc$||1}

#-googleapis:gax-go:v2.11.0:googleapis_gax_go_v2/vendor/github.com/googleapis/gax-go/v2
#+googleapis:gax-go:v2.11.0:googleapis_gax_go_v2/vendor/github.com/googleapis/gax-go
GH_TUPLE:=	${GH_TUPLE:S|/gax-go/v2$|/gax-go|1}

# googleapis:google-cloud-go:v0.110.7:googleapis_google_cloud_go/vendor/cloud.google.com/go
#-googleapis:google-cloud-go:v1.1.1:googleapis_google_cloud_go_iam/vendor/cloud.google.com/go/iam
#-googleapis:google-cloud-go:v1.30.1:googleapis_google_cloud_go_storage/vendor/cloud.google.com/go/storage
#+googleapis:google-cloud-go:storage/v1.30.1:googleapis_google_cloud_go_storage
GH_TUPLE:=	${GH_TUPLE:C,:([^:]+:[^:/]+)/.*/cloud.google.com/go/(storage)$,:\2/\1,1}
GH_TUPLE:=	${GH_TUPLE:N*/cloud.google.com/go/*}

#-hashicorp:consul:v1.13.0:hashicorp_consul_api/vendor/github.com/hashicorp/consul/api
#+hashicorp:consul:v1.13.0:hashicorp_consul_api/vendor/github.com/hashicorp/consul
GH_TUPLE:=	${GH_TUPLE:S|/consul/api$|/consul|}

#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_azure
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_consul
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_cos_1
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_gcs
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_kubernetes
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_oss_1
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_pg_1
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_s3_1
#-hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_legacy
#+hashicorp:terraform:fc3b1ed17408:hashicorp_terraform_backend
GH_TUPLE:=	${GH_TUPLE:Nhashicorp\:terraform\:[0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f][0-9a-f]\:hashicorp_terraform_*}

#-hashicorp:terraform::hashicorp_terraform_azure/github.com/hashicorp/terraform/internal/backend/remote-state/azure
#-hashicorp:terraform::hashicorp_terraform_consul/github.com/hashicorp/terraform/internal/backend/remote-state/consul
#-hashicorp:terraform::hashicorp_terraform_cos/github.com/hashicorp/terraform/internal/backend/remote-state/cos
#-hashicorp:terraform::hashicorp_terraform_gcs/github.com/hashicorp/terraform/internal/backend/remote-state/gcs
#-hashicorp:terraform::hashicorp_terraform_kubernetes/github.com/hashicorp/terraform/internal/backend/remote-state/kubernetes
#-hashicorp:terraform::hashicorp_terraform_oss/github.com/hashicorp/terraform/internal/backend/remote-state/oss
#-hashicorp:terraform::hashicorp_terraform_pg_1/github.com/hashicorp/terraform/internal/backend/remote-state/pg
#-hashicorp:terraform::hashicorp_terraform_s3_1/github.com/hashicorp/terraform/internal/backend/remote-state/s3
#-hashicorp:terraform::hashicorp_terraform_legacy_1/github.com/hashicorp/terraform/internal/legacy
# hashicorp:yamux:v0.1.1:hashicorp_yamux/vendor/github.com/hashicorp/yamux
GH_TUPLE:=	${GH_TUPLE:Nhashicorp\:terraform\:\:*}

#-tencentcloud:tencentcloud-sdk-go:v1.0.588:tencentcloud_tencentcloud_sdk_go_common/vendor/github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common
#+tencentcloud:tencentcloud-sdk-go:v1.0.588:tencentcloud_tencentcloud_sdk_go_common
GH_TUPLE:=	${GH_TUPLE:S|/vendor/github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/common$||1}

#-tencentcloud:tencentcloud-sdk-go:v1.0.588:tencentcloud_tencentcloud_sdk_go_sts/vendor/github.com/tencentcloud/tencentcloud-sdk-go/tencentcloud/sts
GH_TUPLE:=	${GH_TUPLE:N*/tencentcloud-sdk-go/*}

#-GoogleCloudPlatform:opentelemetry-operations-go:d637680bde0c:googlecloudplatform_opentelemetry_operations_go_gcp
GH_TUPLE:=	${GH_TUPLE:NGoogleCloudPlatform\:opentelemetry-operations-go\:*}

#-envoyproxy:go-control-plane:v1.32.4:envoyproxy_go_control_plane_envoy/vendor/github.com/envoyproxy/go-control-plane/envoy
#+envoyproxy:go-control-plane:envoy/v1.32.4:envoyproxy_go_control_plane/vendor/github.com/envoyproxy/go-control-plane
GH_TUPLE:=	${GH_TUPLE:C,:([^:]+:[^:]+/envoyproxy/go-control-plane)/(envoy)$,:\2/\1,1}

#-cncf:xds:d92e9ce0af51:cncf_xds_go/vendor/github.com/cncf/xds/go
#+cncf:xds:d92e9ce0af51:cncf_xds_go/vendor/github.com/cncf/xds
GH_TUPLE:=	${GH_TUPLE:S|/xds/go$|/xds|1}

#-jcmturner:gokrb5:v8.4.4:jcmturner_gokrb5_v8/vendor/github.com/jcmturner/gokrb5/v8
#+jcmturner:gokrb5:v8.4.4:jcmturner_gokrb5_v8/vendor/github.com/jcmturner/gokrb5
GH_TUPLE:=	${GH_TUPLE:S|/gokrb5/v8$|/gokrb5|1}

#-jcmturner:rpc:v2.0.3:jcmturner_rpc_v2/vendor/github.com/jcmturner/rpc/v2
#+jcmturner:rpc:v2.0.3:jcmturner_rpc_v2/vendor/github.com/jcmturner/rpc
GH_TUPLE:=	${GH_TUPLE:S|/jcmturner/rpc/v2$|/jcmturner/rpc|1}

GH_TUPLE+=	golang:protobuf:v1.5.4:golang_protobuf/vendor/github.com/golang/protobuf

.sinclude "${.CURDIR}/generated.deps.mk"
.include <bsd.port.mk>
