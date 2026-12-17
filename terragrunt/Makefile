PORTNAME=	terragrunt
PORTVERSION=	1.2.4
DISTVERSIONPREFIX=	v
CATEGORIES=	local sysutils
PKGNAMESUFFIX?=	-local

MAINTAINER=	dutra@FreeBSD.org
COMMENT=	Terragrunt is a thin wrapper for Terraform
WWW=		https://terragrunt.gruntwork.io/

LICENSE=	MIT
LICENSE_FILE=	${WRKSRC}/LICENSE.txt

BUILD_DEPENDS+=	ast:local/ast
BUILD_DEPENDS+=	garble:local/garble

USES=		go:modules

GO_MODULE=	github.com/gruntwork-io/terragrunt

CGO_ENABLED=	0
GO_LDFLAGS+=	-w
GO_LDFLAGS+=	-X ${GO_MODULE}/internal/version.Version=${PORTVERSION}
GO_ENV+=	GOEXPERIMENT=norandomizedheapbase64

PLIST_FILES=	bin/${PORTNAME}

pre-build: .PHONY
	${RM} -r ${WRKSRC}/vendor/github.com/GoogleCloudPlatform
	${RM} -r ${WRKSRC}/vendor/go.opentelemetry.io
	${RM} ${WRKSRC}/vendor/github.com/Azure/azure-sdk-for-go/sdk/azcore/runtime/policy_http_trace.go
	${RM} ${WRKSRC}/vendor/google.golang.org/grpc/trace_withtrace.go
	${FIND} ${WRKSRC} '(' \
		-name opentelemetry -or \
		-name telemetry -or \
		-name tracing \
	')' -type d -print -exec ${RM} -r -- {} +
	${FIND} ${WRKSRC} '(' \
		-name '*_test.go' -or \
		-name opentelemetry.go -or \
		-name otel.go -or \
		-name telemetry.go -or \
		-name trace.go -or \
		-name tracing.go \
	')' -type f -not -path '*/golang.org/x/net/trace/*' -delete
	${LOCALBASE}/bin/ast aws-smithy-go --verbose --directory ${WRKSRC}/vendor/github.com/aws ./...

do-build: .PHONY
	( cd ${GO_WRKSRC} && ${ECHO_MSG} "===>  Building ${PORTNAME} from ." && \
		${SETENVI} ${WRK_ENV} ${MAKE_ENV} ${GO_ENV} GOMAXPROCS=${MAKE_JOBS_NUMBER} GOPROXY=off \
			${LOCALBASE}/bin/garble -tiny build ${GO_BUILDFLAGS} -o ${GO_WRKDIR_BIN}/${PORTNAME} . )

.include <bsd.port.mk>
